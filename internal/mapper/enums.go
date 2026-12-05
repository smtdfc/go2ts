package mapper

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"

	"github.com/smtdfc/go2ts/internal/diag"
	"github.com/smtdfc/go2ts/internal/loader"
	"github.com/smtdfc/go2ts/internal/model"
)

type enumGroup struct {
	key     string
	obj     types.Object
	members []model.EnumMember
	doc     string
	pos     token.Pos
	style   *model.EnumStyle
}

type enumCollector struct {
	opt     Options
	diag    *diag.Collector
	fset    *token.FileSet
	groups  map[string]*enumGroup
	pending []pendingConst
	byName  map[types.Object]string
}

func (c *enumCollector) groupKey(named *types.Named) string {
	if c.byName[named.Obj()] == "" {
		c.byName[named.Obj()] = "group-" + strconv.Itoa(len(c.byName))
	}
	return c.byName[named.Obj()]
}

func collectEnums(pkgs []*loader.Package, opt Options, d *diag.Collector, fset *token.FileSet) *enumCollector {
	c := &enumCollector{
		opt: opt, diag: d, fset: fset,
		groups: map[string]*enumGroup{},
		byName: map[types.Object]string{},
	}
	for _, pkg := range pkgs {
		c.collectSpecs(pkg)
	}
	c.fillGroups()
	return c
}

func (c *enumCollector) collectSpecs(pkg *loader.Package) {
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			c.collectGenDecl(pkg, gen)
		}
	}
}

func (c *enumCollector) collectGenDecl(pkg *loader.Package, gen *ast.GenDecl) {
	genDirs := parseDirectives(gen.Doc)
	for _, spec := range gen.Specs {
		valueSpec, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		dirs := parseDirectives(valueSpec.Doc, valueSpec.Comment)
		if genDirs.Ignore || dirs.Ignore {
			continue
		}
		for _, ident := range valueSpec.Names {
			obj, ok := pkg.Info.Defs[ident].(*types.Const)
			if !ok {
				continue
			}
			if obj.Name() == "_" {
				continue
			}
			c.pending = append(c.pending, pendingConst{
				obj: obj, name: ident.Name, dirs: dirs, pos: ident.Pos(),
				spec: valueSpec, gen: gen,
			})
		}
	}
}

type pendingConst struct {
	obj  *types.Const
	name string
	dirs Directives
	pos  token.Pos
	spec *ast.ValueSpec
	gen  *ast.GenDecl
}

func (c *enumCollector) fillGroups() {
	for _, item := range c.pending {
		named := enumBaseType(item.obj.Type())
		if named == nil {
			continue
		}
		literal, ok := constantLiteral(item.obj.Val())
		if !ok {
			c.diag.Warn(c.fset.Position(item.pos), "constant %s has an unsupported value", item.obj.Name())
			continue
		}
		name := item.name
		if item.dirs.Name != "" {
			name = item.dirs.Name
		}
		groupKey := c.groupKey(named)
		group := c.groups[groupKey]
		if group == nil {
			group = &enumGroup{obj: named.Obj(), pos: item.pos, key: groupKey}
			c.groups[groupKey] = group
		}
		group.members = append(group.members, model.EnumMember{
			Name: name, Value: literal, Doc: docText(item.spec.Doc, item.spec.Comment),
		})
		if item.dirs.Enum != nil {
			group.style = item.dirs.Enum
		}
		if group.doc == "" {
			group.doc = docText(item.gen.Doc, item.spec.Doc)
		}
	}
}

func enumBaseType(t types.Type) *types.Named {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return nil
	}
	basic, ok := named.Underlying().(*types.Basic)
	if !ok {
		return nil
	}
	info := basic.Info()
	if info&(types.IsString|types.IsInteger|types.IsFloat|types.IsBoolean) == 0 {
		return nil
	}
	return named
}

func (c *enumCollector) groupFor(obj types.Object) *enumGroup {
	if named, ok := types.Unalias(obj.Type()).(*types.Named); ok {
		return c.groups[c.groupKey(named)]
	}
	return nil
}

func (c *enumCollector) build(group *enumGroup, fallback model.EnumStyle) model.Enum {
	style := fallback
	if group.style != nil {
		style = *group.style
	}
	return model.Enum{
		Name: group.obj.Name(), Members: group.members, Style: style, Doc: group.doc,
	}
}

func (c *enumCollector) isEnumConst(obj types.Object) bool {
	named := enumBaseType(obj.Type())
	if named == nil {
		return false
	}
	return c.groups[c.groupKey(named)] != nil
}
