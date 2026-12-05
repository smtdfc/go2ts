package ts

import "github.com/smtdfc/go2ts/internal/model"

func writeUnion(w *Writer, alias model.Alias, opt Options) {
	writeAlias(w, alias, opt)
}

func isUnionType(t model.Type) bool {
	switch t.(type) {
	case model.Union, model.Intersection:
		return true
	}
	return false
}
