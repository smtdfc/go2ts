package mapper

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"

	"github.com/smtdfc/go2ts/internal/diag"
	"github.com/smtdfc/go2ts/internal/loader"
	"github.com/smtdfc/go2ts/internal/model"
)

type typeInfo struct {
	doc  string
	dirs Directives
}

func Map(pkgs []*loader.Package, opt Options, d *diag.Collector) []model.File {
	fset := token.NewFileSet()
	if len(pkgs) > 0 {
		fset = pkgs[0].Fset
	}
	declared, infos := collectDeclared(pkgs)
	paths := map[string]string{}
	for _, pkg := range pkgs {
		paths[pkg.ImportPath] = pkg.Name
	}
	tm := newTypeMapper(opt, d, fset, declared, paths)
	enums := collectEnums(pkgs, opt, d, fset)

	var files []model.File
	for _, pkg := range pkgs {
		file := model.File{Package: pkg.Name, Path: pkg.ImportPath}
		for _, syntax := range pkg.Syntax {
			for _, decl := range syntax.Decls {
				file.Decls = append(file.Decls, mapDecl(pkg, decl, tm, enums, infos, opt)...)
			}
		}
		if opt.Order == model.OrderAlphabetical {
			sort.SliceStable(file.Decls, func(i, j int) bool {
				return declName(file.Decls[i]) < declName(file.Decls[j])
			})
		}
		for name := range tm.placeholders {
			if !declaredName(declared, name) {
				file.Placeholders = append(file.Placeholders, name)
			}
		}
		sort.Strings(file.Placeholders)
		files = append(files, file)
	}
	return files
}

func collectDeclared(pkgs []*loader.Package) (map[types.Object]bool, map[types.Object]typeInfo) {
	declared := map[types.Object]bool{}
	infos := map[types.Object]typeInfo{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Syntax {
			for _, decl := range file.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.TYPE {
					continue
				}
				for _, spec := range gen.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					obj, ok := pkg.Info.Defs[typeSpec.Name].(*types.TypeName)
					if !ok {
						continue
					}
					declared[obj] = true
					infos[obj] = typeInfo{
						doc:  docText(gen.Doc, typeSpec.Doc, typeSpec.Comment),
						dirs: parseDirectives(gen.Doc, typeSpec.Doc, typeSpec.Comment),
					}
				}
			}
		}
	}
	return declared, infos
}

func declaredName(declared map[types.Object]bool, name string) bool {
	for obj := range declared {
		if obj.Name() == name {
			return true
		}
	}
	return false
}

func mapDecl(pkg *loader.Package, node ast.Decl, tm *typeMapper, enums *enumCollector, infos map[types.Object]typeInfo, opt Options) []model.Decl {
	gen, ok := node.(*ast.GenDecl)
	if !ok || parseDirectives(gen.Doc).Ignore {
		return nil
	}
	switch gen.Tok {
	case token.TYPE:
		var result []model.Decl
		for _, spec := range gen.Specs {
			if decl := mapTypeSpec(pkg, gen, spec, tm, enums, infos, opt); decl != nil {
				result = append(result, decl)
			}
		}
		return result
	case token.CONST:
		return mapConstSpecs(pkg, gen, enums, opt)
	case token.VAR:
		if !opt.IncludeVars {
			return nil
		}
		var result []model.Decl
		for _, spec := range gen.Specs {
			if valueSpec, ok := spec.(*ast.ValueSpec); ok {
				result = append(result, mapVars(pkg, gen, valueSpec, tm)...)
			}
		}
		return result
	}
	return nil
}

func mapTypeSpec(pkg *loader.Package, gen *ast.GenDecl, spec ast.Spec, tm *typeMapper, enums *enumCollector, infos map[types.Object]typeInfo, opt Options) model.Decl {
	typeSpec, ok := spec.(*ast.TypeSpec)
	if !ok {
		return nil
	}
	obj, ok := pkg.Info.Defs[typeSpec.Name].(*types.TypeName)
	if !ok {
		return nil
	}
	dirs := parseDirectives(gen.Doc, typeSpec.Doc, typeSpec.Comment)
	if dirs.Ignore {
		return nil
	}
	doc := docText(gen.Doc, typeSpec.Doc, typeSpec.Comment)
	name := obj.Name()
	if dirs.Name != "" {
		name = dirs.Name
	}
	if group := enums.groupFor(obj); group != nil {
		value := enums.build(group, opt.EnumStyle)
		value.Name = name
		if doc != "" {
			value.Doc = doc
		}
		if info, ok := infos[obj]; ok && info.dirs.Enum != nil {
			value.Style = *info.dirs.Enum
		}
		return value
	}
	if dirs.Type != "" {
		return model.Alias{Name: name, Type: model.Raw{Code: dirs.Type}, Doc: doc}
	}
	if typeSpec.Assign.IsValid() {
		aliasType := pkg.Info.TypeOf(typeSpec.Type)
		if aliasType == nil {
			aliasType = obj.Type()
		}
		return model.Alias{
			Name: name, Type: tm.mapType(aliasType, typeSpec.Pos()), Doc: doc,
			TypeParams: tm.mapTypeParamsFromAST(typeSpec, pkg.Info),
		}
	}
	underlying := obj.Type().Underlying()
	if st, ok := underlying.(*types.Struct); ok {
		var astFields []*ast.Field
		if structType, ok := typeSpec.Type.(*ast.StructType); ok {
			astFields = structType.Fields.List
		}
		fields, extends := tm.mapGoFields(goFieldsFromAST(st, astFields), 0, map[string]bool{})
		named, _ := obj.Type().(*types.Named)
		return model.Interface{
			Name: name, Fields: fields, Extends: extends, Doc: doc,
			TypeParams: tm.mapTypeParams(named, typeSpec.Pos()),
		}
	}
	if iface, ok := underlying.(*types.Interface); ok {
		if isMethodOnly(iface) {
			if opt.MethodOnly != model.MethodSkip {
				tm.warn(typeSpec.Pos(), "interface %s has methods but no type set; mapped to unknown", obj.Name())
			}
			return nil
		}
	}
	named, _ := obj.Type().(*types.Named)
	return model.Alias{
		Name: name, Type: tm.mapType(underlying, typeSpec.Pos()), Doc: doc,
		TypeParams: tm.mapTypeParams(named, typeSpec.Pos()),
	}
}

func mapConstSpecs(pkg *loader.Package, gen *ast.GenDecl, enums *enumCollector, opt Options) []model.Decl {
	var result []model.Decl
	genDirs := parseDirectives(gen.Doc)
	for _, spec := range gen.Specs {
		valueSpec, ok := spec.(*ast.ValueSpec)
		if !ok || genDirs.Ignore || parseDirectives(valueSpec.Doc, valueSpec.Comment).Ignore {
			continue
		}
		dirs := parseDirectives(valueSpec.Doc, valueSpec.Comment)
		for _, ident := range valueSpec.Names {
			obj, ok := pkg.Info.Defs[ident].(*types.Const)
			if !ok || obj.Name() == "_" || enums.isEnumConst(obj) {
				continue
			}
			if !isExported(obj.Name()) && !opt.IncludeUnexported {
				continue
			}
			result = append(result, constDecl(obj, dirs, docText(gen.Doc, valueSpec.Doc)))
		}
	}
	return result
}

func declName(decl model.Decl) string {
	switch v := decl.(type) {
	case model.Interface:
		return v.Name
	case model.Alias:
		return v.Name
	case model.Enum:
		return v.Name
	case model.Const:
		return v.Name
	case model.DeclareConst:
		return v.Name
	}
	return ""
}
