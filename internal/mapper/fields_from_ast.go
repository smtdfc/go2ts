package mapper

import (
	"go/ast"
	"go/token"
	"go/types"
)

func goFieldsFromAST(st *types.Struct, fields []*ast.Field) []goField {
	result := make([]goField, 0, st.NumFields())
	index := 0
	for _, astField := range fields {
		count := len(astField.Names)
		if count == 0 {
			count = 1
		}
		doc := docText(astField.Doc, astField.Comment)
		dirs := parseDirectives(astField.Doc, astField.Comment)
		for i := 0; i < count && index < st.NumFields(); i++ {
			field := st.Field(index)
			name := field.Name()
			if i < len(astField.Names) {
				name = astField.Names[i].Name
			}
			result = append(result, goField{
				Name: name, Var: field, Type: field.Type(), Tag: st.Tag(index),
				Doc: doc, Dir: dirs, Pos: posOf(astField, field.Pos()), Anonymous: field.Anonymous(),
			})
			index++
		}
	}
	for index < st.NumFields() {
		field := st.Field(index)
		result = append(result, goField{
			Name: field.Name(), Var: field, Type: field.Type(), Tag: st.Tag(index),
			Pos: field.Pos(), Anonymous: field.Anonymous(),
		})
		index++
	}
	return result
}

func posOf(node ast.Node, fallback token.Pos) token.Pos {
	if node != nil && node.Pos().IsValid() {
		return node.Pos()
	}
	return fallback
}
