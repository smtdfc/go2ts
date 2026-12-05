package mapper

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/smtdfc/go2ts/internal/loader"
	"github.com/smtdfc/go2ts/internal/model"
)

func mapVars(pkg *loader.Package, gen *ast.GenDecl, spec *ast.ValueSpec, m *typeMapper) []model.Decl {
	var result []model.Decl
	genDirs := parseDirectives(gen.Doc)
	dirs := parseDirectives(spec.Doc, spec.Comment)
	if genDirs.Ignore || dirs.Ignore {
		return nil
	}
	for i, ident := range spec.Names {
		obj, ok := pkg.Info.Defs[ident].(*types.Var)
		if !ok || obj.Name() == "_" || (!isExported(obj.Name()) && !m.opt.IncludeUnexported) {
			continue
		}
		name := obj.Name()
		if dirs.Name != "" {
			name = dirs.Name
		}
		doc := docText(gen.Doc, spec.Doc)
		if i < len(spec.Values) {
			if value, ok := exprToTS(spec.Values[i], pkg.Info, 0); ok {
				result = append(result, model.Const{Name: name, Value: model.Literal{Raw: value}, Doc: doc})
				continue
			}
		}
		result = append(result, model.DeclareConst{
			Name: name, Type: m.mapType(obj.Type(), ident.Pos()), Doc: doc,
		})
	}
	return result
}

func exprToTS(expr ast.Expr, info *types.Info, depth int) (string, bool) {
	if depth > 16 || expr == nil {
		return "", false
	}
	if tv, ok := info.Types[expr]; ok && tv.Value != nil {
		if literal, ok := constantLiteral(tv.Value); ok {
			return literal.Raw, true
		}
	}
	switch v := expr.(type) {
	case *ast.ParenExpr:
		return exprToTS(v.X, info, depth+1)
	case *ast.Ident:
		switch v.Name {
		case "true", "false", "nil":
			return v.Name, true
		}
	case *ast.BasicLit:
		return basicLitToTS(v)
	case *ast.UnaryExpr:
		if v.Op == token.SUB || v.Op == token.ADD {
			inner, ok := exprToTS(v.X, info, depth+1)
			if ok {
				sign := "+"
				if v.Op == token.SUB {
					sign = "-"
				}
				return sign + inner, true
			}
		}
	case *ast.CompositeLit:
		return compositeToTS(v, info, depth+1)
	}
	return "", false
}

func basicLitToTS(lit *ast.BasicLit) (string, bool) {
	switch lit.Kind {
	case token.STRING:
		value, err := strconv.Unquote(lit.Value)
		if err != nil {
			return "", false
		}
		return strconv.Quote(value), true
	case token.CHAR:
		value, err := strconv.Unquote(lit.Value)
		if err != nil {
			return "", false
		}
		runes := []rune(value)
		if len(runes) != 1 {
			return "", false
		}
		return strconv.Itoa(int(runes[0])), true
	case token.INT, token.FLOAT:
		return strings.TrimSuffix(lit.Value, "i"), true
	}
	return "", false
}

func compositeToTS(lit *ast.CompositeLit, info *types.Info, depth int) (string, bool) {
	t := info.TypeOf(lit)
	if t == nil {
		return "", false
	}
	underlying := types.Unalias(t).Underlying()
	if _, ok := underlying.(*types.Slice); ok {
		return compositeSequence(lit.Elts, info, depth, "[", "]")
	}
	if _, ok := underlying.(*types.Array); ok {
		return compositeSequence(lit.Elts, info, depth, "[", "]")
	}
	if _, ok := underlying.(*types.Map); ok {
		return compositeMap(lit.Elts, info, depth)
	}
	return compositeMap(lit.Elts, info, depth)
}

func compositeSequence(elts []ast.Expr, info *types.Info, depth int, open, close string) (string, bool) {
	parts := make([]string, 0, len(elts))
	for _, elt := range elts {
		value, ok := exprToTS(elt, info, depth+1)
		if !ok {
			return "", false
		}
		parts = append(parts, value)
	}
	return open + strings.Join(parts, ", ") + close, true
}

func compositeMap(elts []ast.Expr, info *types.Info, depth int) (string, bool) {
	parts := make([]string, 0, len(elts))
	for _, elt := range elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return "", false
		}
		key, ok := exprToTS(kv.Key, info, depth+1)
		if !ok {
			return "", false
		}
		value, ok := exprToTS(kv.Value, info, depth+1)
		if !ok {
			return "", false
		}
		parts = append(parts, key+": "+value)
	}
	return "{ " + strings.Join(parts, ", ") + " }", true
}
