package mapper

import (
	"go/constant"
	"go/token"
	"go/types"
	"strconv"

	"github.com/smtdfc/go2ts/internal/model"
)

func constantLiteral(value constant.Value) (model.Literal, bool) {
	if value == nil || value.Kind() == constant.Unknown {
		return model.Literal{}, false
	}
	switch value.Kind() {
	case constant.String:
		return model.StringLiteralType(constant.StringVal(value)), true
	case constant.Bool:
		return model.BoolLiteralType(constant.BoolVal(value)), true
	case constant.Int:
		return model.NumberLiteralType(value.ExactString()), true
	case constant.Float:
		if f, exact := constant.Float64Val(value); exact {
			return model.NumberLiteralType(strconv.FormatFloat(f, 'g', -1, 64)), true
		}
		return model.NumberLiteralType(value.ExactString()), true
	}
	return model.Literal{}, false
}

func constDecl(obj *types.Const, dirs Directives, doc string) model.Decl {
	literal, ok := constantLiteral(obj.Val())
	if !ok {
		return model.DeclareConst{Name: obj.Name(), Type: model.Primitive{Name: "unknown"}, Doc: doc}
	}
	name := obj.Name()
	if dirs.Name != "" {
		name = dirs.Name
	}
	return model.Const{Name: name, Value: literal, Doc: doc}
}

func constPosition(obj *types.Const, fset *token.FileSet) token.Position {
	return fset.Position(obj.Pos())
}
