package mapper

import (
	"go/token"
	"go/types"

	"github.com/smtdfc/go2ts/internal/model"
)

type goField struct {
	Name      string
	Var       *types.Var
	Type      types.Type
	Tag       string
	Doc       string
	Dir       Directives
	Pos       token.Pos
	Anonymous bool
}

func (m *typeMapper) mapFields(st *types.Struct, pos token.Pos) []model.Field {
	fields := make([]goField, st.NumFields())
	for i := 0; i < st.NumFields(); i++ {
		v := st.Field(i)
		fields[i] = goField{
			Name: v.Name(), Var: v, Type: v.Type(), Tag: st.Tag(i), Pos: pos, Anonymous: v.Anonymous(),
		}
	}
	result, _ := m.mapGoFields(fields, 0, map[string]bool{})
	return result
}

func (m *typeMapper) mapGoFields(fields []goField, depth int, seen map[string]bool) ([]model.Field, []model.Type) {
	if depth > 12 {
		m.warn(fieldsPosition(fields), "embedded struct nesting too deep; skipping")
		return nil, nil
	}
	var result []model.Field
	var extends []model.Type
	byName := map[string]int{}

	for _, field := range fields {
		if field.Dir.Ignore {
			continue
		}
		info := parseStructTag(field.Tag, m.opt.Tag)
		if info.Skip || info.TS.Skip {
			continue
		}
		if field.Anonymous && !info.HasName && info.TS.Name == "" && m.opt.EmbedStyle != model.EmbedFlatten {
			extends = append(extends, m.mapType(field.Type, field.Pos))
			continue
		}
		if field.Anonymous && !info.HasName && info.TS.Name == "" {
			inner, innerFields := embeddedStruct(field.Type)
			if inner == nil {
				extends = append(extends, m.mapType(field.Type, field.Pos))
				continue
			}
			key := typeKeyFor(inner)
			if seen[key] {
				m.warn(field.Pos, "recursive embedded struct %s; skipping", key)
				continue
			}
			seen[key] = true
			flattened, nested := m.mapGoFields(innerFields, depth+1, seen)
			delete(seen, key)
			for _, f := range flattened {
				addField(&result, byName, f, m, field.Pos)
			}
			extends = append(extends, nested...)
			continue
		}

		name := field.Name
		if info.HasName {
			name = info.Name
		}
		if info.TS.Name != "" {
			name = info.TS.Name
		}
		if !field.Anonymous && !info.HasName && !info.TS.Skip && !isExported(field.Name) && !m.opt.IncludeUnexported {
			continue
		}
		name = fieldCase(name, m.opt.FieldCase)

		converted := m.mapType(field.Type, field.Pos)
		if info.StringAs {
			converted = model.Primitive{Name: "string"}
		}
		if info.TS.Type != "" {
			converted = model.Raw{Code: info.TS.Type}
		}
		optional := info.Optional || info.TS.Optional
		if info.TS.SetOptional {
			optional = info.TS.Optional
		}
		addField(&result, byName, model.Field{
			Name: name, Type: converted, Optional: optional,
			Readonly: m.opt.Readonly || info.TS.Readonly, Doc: field.Doc,
		}, m, field.Pos)
	}
	return result, extends
}

func addField(result *[]model.Field, byName map[string]int, field model.Field, m *typeMapper, pos token.Pos) {
	if index, ok := byName[field.Name]; ok {
		m.warn(pos, "duplicate field %q; keeping the outer declaration", field.Name)
		(*result)[index] = field
		return
	}
	byName[field.Name] = len(*result)
	*result = append(*result, field)
}

func embeddedStruct(t types.Type) (types.Type, []goField) {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		if st, ok := t.(*types.Struct); ok {
			return st, fieldsOf(st)
		}
		return nil, nil
	}
	st, ok := named.Underlying().(*types.Struct)
	if !ok {
		return nil, nil
	}
	return named, fieldsOf(st)
}

func fieldsOf(st *types.Struct) []goField {
	fields := make([]goField, st.NumFields())
	for i := 0; i < st.NumFields(); i++ {
		v := st.Field(i)
		fields[i] = goField{
			Name: v.Name(), Var: v, Type: v.Type(), Tag: st.Tag(i), Pos: v.Pos(), Anonymous: v.Anonymous(),
		}
	}
	return fields
}

func isExported(name string) bool {
	return name != "" && name[0] >= 'A' && name[0] <= 'Z'
}

func typeKeyFor(t types.Type) string {
	if named, ok := t.(*types.Named); ok {
		return typeName(named.Obj())
	}
	return t.String()
}

func fieldsPosition(fields []goField) token.Pos {
	if len(fields) > 0 {
		return fields[0].Pos
	}
	return token.NoPos
}
