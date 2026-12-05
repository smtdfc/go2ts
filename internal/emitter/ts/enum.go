package ts

import (
	"strings"

	"github.com/smtdfc/go2ts/internal/model"
)

func writeEnum(w *Writer, e model.Enum, opt Options) {
	w.Doc(e.Doc)
	switch e.Style {
	case model.EnumEnum:
		writeEnumDeclaration(w, e, opt)
	case model.EnumConstObject:
		writeConstObject(w, e, opt)
	default:
		writeUnionEnum(w, e, opt)
	}
}

func writeUnionEnum(w *Writer, e model.Enum, opt Options) {
	var b strings.Builder
	b.WriteString(exportKeyword(opt))
	b.WriteString("type ")
	b.WriteString(TypeName(e.Name))
	b.WriteString(" = ")
	for i, member := range e.Members {
		if i > 0 {
			b.WriteString(" | ")
		}
		b.WriteString(member.Value.Raw)
	}
	if len(e.Members) == 0 {
		b.WriteString("never")
	}
	b.WriteByte(';')
	w.Line(b.String())
}

func writeEnumDeclaration(w *Writer, e model.Enum, opt Options) {
	w.Line(exportKeyword(opt) + "enum " + TypeName(e.Name) + " {")
	w.Push()
	for _, member := range e.Members {
		line := PropertyName(member.Name) + " = " + member.Value.Raw + ","
		if member.Doc != "" {
			w.Doc(member.Doc)
		}
		w.Line(line)
	}
	w.Pop()
	w.Line("}")
}

func writeConstObject(w *Writer, e model.Enum, opt Options) {
	prefix := exportKeyword(opt)
	w.Line(prefix + "const " + TypeName(e.Name) + " = {")
	w.Push()
	for _, member := range e.Members {
		if member.Doc != "" {
			w.Doc(member.Doc)
		}
		w.Line(PropertyName(member.Name) + ": " + member.Value.Raw + ",")
	}
	w.Pop()
	w.Line("} as const;")
	w.Line(prefix + "type " + TypeName(e.Name) + " = typeof " + TypeName(e.Name) + "[keyof typeof " + TypeName(e.Name) + "];")
}
