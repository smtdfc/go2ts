package mapper

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
)

func CheckSource(src string) error {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fuzz.go", src, parser.ParseComments)
	if err != nil {
		return err
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := &types.Config{Error: func(err error) {}, IgnoreFuncBodies: true}
	_, _ = conf.Check("fuzz", fset, []*ast.File{file}, info)
	return nil
}
