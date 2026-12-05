package ts

import (
	"strings"

	"github.com/smtdfc/go2ts/internal/model"
)

func writeConst(w *Writer, c model.Const, opt Options) {
	w.Doc(c.Doc)
	w.Line(exportKeyword(opt) + "const " + TypeName(c.Name) + " = " + c.Value.Raw + " as const;")
}

func writeDeclareConst(w *Writer, c model.DeclareConst, opt Options) {
	w.Doc(c.Doc)
	var b strings.Builder
	b.WriteString(exportKeyword(opt))
	b.WriteString("declare const ")
	b.WriteString(TypeName(c.Name))
	b.WriteString(": ")
	var nested = NewWriter()
	writeType(nested, c.Type, opt)
	b.WriteString(strings.TrimSuffix(nested.String(), "\n"))
	b.WriteByte(';')
	w.Line(b.String())
}
