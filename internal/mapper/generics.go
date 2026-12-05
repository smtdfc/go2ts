package mapper

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/smtdfc/go2ts/internal/model"
)

func (m *typeMapper) mapTypeParamsFromAST(spec *ast.TypeSpec, info *types.Info) []model.TypeParam {
	if spec.TypeParams == nil {
		return nil
	}
	var result []model.TypeParam
	for _, field := range spec.TypeParams.List {
		for _, ident := range field.Names {
			obj, ok := info.Defs[ident].(*types.TypeName)
			if !ok {
				continue
			}
			param, ok := obj.Type().(*types.TypeParam)
			if !ok {
				continue
			}
			result = append(result, model.TypeParam{
				Name: ident.Name, Constraint: m.mapConstraint(param.Constraint(), ident.Pos()),
			})
		}
	}
	return result
}

func (m *typeMapper) mapTypeParams(named *types.Named, pos token.Pos) []model.TypeParam {
	params := named.TypeParams()
	if params == nil || params.Len() == 0 {
		return nil
	}
	result := make([]model.TypeParam, 0, params.Len())
	for i := 0; i < params.Len(); i++ {
		param := params.At(i)
		result = append(result, model.TypeParam{
			Name:       param.Obj().Name(),
			Constraint: m.mapConstraint(param.Constraint(), pos),
		})
	}
	return result
}
