package ts

import (
	"strings"

	"github.com/smtdfc/go2ts/internal/model"
)

func writeInterface(w *Writer, iface model.Interface, opt Options) {
	w.Doc(iface.Doc)
	var head strings.Builder
	head.WriteString(exportKeyword(opt))
	head.WriteString("interface ")
	head.WriteString(TypeName(iface.Name))
	writeTypeParams(&head, iface.TypeParams, opt)
	if len(iface.Extends) > 0 {
		head.WriteString(" extends ")
		for i, parent := range iface.Extends {
			if i > 0 {
				head.WriteString(", ")
			}
			var nested = NewWriter()
			writeType(nested, parent, opt)
			head.WriteString(strings.TrimSuffix(nested.String(), "\n"))
		}
	}
	head.WriteString(" {")
	w.Line(head.String())
	w.Push()
	for _, field := range iface.Fields {
		writeField(w, field, opt)
	}
	w.Pop()
	w.Line("}")
}

func writeTypeParams(b *strings.Builder, params []model.TypeParam, opt Options) {
	if len(params) == 0 {
		return
	}
	b.WriteByte('<')
	for i, param := range params {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(TypeName(param.Name))
		if param.Constraint == nil {
			continue
		}
		b.WriteString(" extends ")
		var nested = NewWriter()
		writeType(nested, param.Constraint, opt)
		b.WriteString(strings.TrimSuffix(nested.String(), "\n"))
	}
	b.WriteByte('>')
}
