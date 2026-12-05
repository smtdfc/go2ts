package ts

import (
	"strings"

	"github.com/smtdfc/go2ts/internal/model"
)

func writeType(w *Writer, t model.Type, opt Options) {
	switch v := t.(type) {
	case nil:
		w.b.WriteString("unknown")
	case model.Primitive:
		w.b.WriteString(v.Name)
	case model.Raw:
		w.b.WriteString(v.Code)
	case model.Param:
		w.b.WriteString(TypeName(v.Name))
	case model.Literal:
		w.b.WriteString(v.Raw)
	case model.Named:
		writeNamed(w, v, opt)
	case model.Nullable:
		writeNullish(w, v.Elem, "null", opt)
	case model.Array:
		if needsParentheses(v.Elem) {
			w.b.WriteByte('(')
			writeType(w, v.Elem, opt)
			w.b.WriteString(")[]")
			return
		}
		writeType(w, v.Elem, opt)
		w.b.WriteString("[]")
	case model.Record:
		w.b.WriteString("Record<")
		writeType(w, v.Key, opt)
		w.b.WriteString(", ")
		writeType(w, v.Value, opt)
		w.b.WriteByte('>')
	case model.Object:
		writeObject(w, v.Fields, opt)
	case model.Union:
		writeJoined(w, v.Members, " | ", opt)
	case model.Intersection:
		writeJoined(w, v.Members, " & ", opt)
	default:
		w.b.WriteString("unknown")
	}
}

func writeNamed(w *Writer, named model.Named, opt Options) {
	name := named.Name
	if opt.Split && named.ImportPath != "" && named.Pkg != opt.CurrentPackage {
		name = named.Pkg + "." + name
	}
	w.b.WriteString(TypeName(name))
	if len(named.Args) > 0 {
		w.b.WriteByte('<')
		for i, arg := range named.Args {
			if i > 0 {
				w.b.WriteString(", ")
			}
			writeType(w, arg, opt)
		}
		w.b.WriteByte('>')
	}
}

func writeNullish(w *Writer, elem model.Type, nullish string, opt Options) {
	writeType(w, elem, opt)
	writeNullSuffix(w, elem, nullish)
}

func writeNullSuffix(w *Writer, elem model.Type, nullish string) {
	if hasPrimitive(elem, nullish) || isNullable(elem) {
		return
	}
	w.b.WriteString(" | ")
	w.b.WriteString(nullish)
}

func isNullable(t model.Type) bool {
	if _, ok := t.(model.Nullable); ok {
		return true
	}
	if union, ok := t.(model.Union); ok {
		for _, member := range union.Members {
			if isNullable(member) {
				return true
			}
		}
	}
	return false
}

func hasPrimitive(t model.Type, name string) bool {
	switch v := t.(type) {
	case model.Primitive:
		return v.Name == name
	case model.Union:
		for _, member := range v.Members {
			if hasPrimitive(member, name) {
				return true
			}
		}
	}
	return false
}

func needsParentheses(t model.Type) bool {
	switch t.(type) {
	case model.Union, model.Intersection, model.Record, model.Object, model.Nullable:
		return true
	}
	return false
}

func writeJoined(w *Writer, members []model.Type, sep string, opt Options) {
	for i, member := range members {
		if i > 0 {
			w.b.WriteString(sep)
		}
		writeType(w, member, opt)
	}
}

func writeObject(w *Writer, fields []model.Field, opt Options) {
	if len(fields) == 0 {
		w.b.WriteString("{}")
		return
	}
	w.b.WriteString("{\n")
	w.Push()
	for _, field := range fields {
		writeField(w, field, opt)
	}
	w.Pop()
	w.Line("}")
}

func writeField(w *Writer, field model.Field, opt Options) {
	if field.Doc != "" {
		w.Doc(field.Doc)
	}
	w.Line(fieldSource(field, opt))
}

func fieldSource(field model.Field, opt Options) string {
	var b strings.Builder
	if field.Readonly {
		b.WriteString("readonly ")
	}
	b.WriteString(PropertyName(field.Name))
	if field.Optional && opt.OptionalStyle == model.OptionalQuestion {
		b.WriteByte('?')
	}
	b.WriteString(": ")
	var w = NewWriter()
	writeType(w, field.Type, opt)
	b.WriteString(w.String())
	if field.Optional {
		switch opt.OptionalStyle {
		case model.OptionalUndefined:
			writeSuffix(&b, field.Type, "undefined")
		case model.OptionalNull:
			writeSuffix(&b, field.Type, "null")
		}
	}
	b.WriteByte(';')
	return b.String()
}

func writeSuffix(b *strings.Builder, t model.Type, nullish string) {
	if hasPrimitive(t, nullish) || model.IsNullish(t) {
		return
	}
	b.WriteString(" | ")
	b.WriteString(nullish)
}
