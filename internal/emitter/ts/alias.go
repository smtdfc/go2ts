package ts

import (
	"strings"

	"github.com/smtdfc/go2ts/internal/model"
)

func writeAlias(w *Writer, alias model.Alias, opt Options) {
	w.Doc(alias.Doc)
	var b strings.Builder
	b.WriteString(exportKeyword(opt))
	b.WriteString("type ")
	b.WriteString(TypeName(alias.Name))
	writeTypeParams(&b, alias.TypeParams, opt)
	b.WriteString(" = ")
	var nested = NewWriter()
	writeType(nested, alias.Type, opt)
	b.WriteString(strings.TrimSuffix(nested.String(), "\n"))
	b.WriteByte(';')
	w.Line(b.String())
}

func writeIntersectionAlias(w *Writer, iface model.Interface, opt Options) {
	w.Doc(iface.Doc)
	var b strings.Builder
	b.WriteString(exportKeyword(opt))
	b.WriteString("type ")
	b.WriteString(TypeName(iface.Name))
	writeTypeParams(&b, iface.TypeParams, opt)
	b.WriteString(" = ")
	var body strings.Builder
	if len(iface.Extends) > 0 {
		for i, parent := range iface.Extends {
			if i > 0 {
				body.WriteString(" & ")
			}
			var nested = NewWriter()
			writeType(nested, parent, opt)
			body.WriteString(strings.TrimSuffix(nested.String(), "\n"))
		}
	}
	if len(iface.Fields) > 0 {
		if body.Len() > 0 {
			body.WriteString(" & ")
		}
		var nested = NewWriter()
		writeObject(nested, iface.Fields, opt)
		body.WriteString(strings.TrimSuffix(nested.String(), "\n"))
	}
	if body.Len() == 0 {
		body.WriteString("{}")
	}
	b.WriteString(body.String())
	b.WriteByte(';')
	w.Line(b.String())
}
