package mapper

import (
	"go/token"
	"go/types"

	"github.com/smtdfc/go2ts/internal/model"
)

func (m *typeMapper) mapInterfaceType(iface *types.Interface, pos token.Pos) model.Type {
	if iface.Empty() {
		return model.Primitive{Name: m.anyName()}
	}
	members := m.interfaceTerms(iface, pos)
	members = model.Dedupe(members)
	switch len(members) {
	case 0:
		if m.opt.MethodOnly == model.MethodUnknown {
			return model.Primitive{Name: "unknown"}
		}
		return model.Primitive{Name: "unknown"}
	case 1:
		return members[0]
	default:
		return model.Union{Members: members}
	}
}

func (m *typeMapper) mapUnionType(union *types.Union, pos token.Pos) model.Type {
	members := m.termTypes(union, pos)
	members = model.Dedupe(members)
	if len(members) == 1 {
		return members[0]
	}
	return model.Union{Members: members}
}

func (m *typeMapper) interfaceTerms(iface *types.Interface, pos token.Pos) []model.Type {
	var members []model.Type
	for i := 0; i < iface.NumEmbeddeds(); i++ {
		embedded := iface.EmbeddedType(i)
		if isComparable(embedded) {
			continue
		}
		switch v := embedded.(type) {
		case *types.Union:
			members = append(members, m.termTypes(v, pos)...)
		case *types.Interface:
			members = append(members, m.interfaceTerms(v, pos)...)
		case *types.Named:
			if inner, ok := v.Underlying().(*types.Interface); ok {
				members = append(members, m.interfaceTerms(inner, pos)...)
			} else {
				members = append(members, m.mapType(v, pos))
			}
		default:
			members = append(members, m.mapType(embedded, pos))
		}
	}
	return members
}

func (m *typeMapper) termTypes(union *types.Union, pos token.Pos) []model.Type {
	var members []model.Type
	for i := 0; i < union.Len(); i++ {
		term := union.Term(i)
		t := term.Type()
		if term.Tilde() {
			t = t.Underlying()
		}
		members = append(members, m.mapType(t, pos))
	}
	return members
}

func (m *typeMapper) mapConstraint(t types.Type, pos token.Pos) model.Type {
	if isComparable(t) {
		return model.Union{Members: []model.Type{
			model.Primitive{Name: "string"},
			model.Primitive{Name: "number"},
		}}
	}
	iface, ok := t.Underlying().(*types.Interface)
	if !ok {
		return m.mapType(t, pos)
	}
	if iface.Empty() {
		return nil
	}
	members := model.Dedupe(m.interfaceTerms(iface, pos))
	if len(members) == 0 {
		return nil
	}
	if len(members) == 1 {
		return members[0]
	}
	return model.Union{Members: members}
}

func (m *typeMapper) anyName() string {
	if m.opt.AnyAs == model.AnyAny {
		return "any"
	}
	return "unknown"
}

func isComparable(t types.Type) bool {
	obj := types.Universe.Lookup("comparable")
	return obj != nil && types.Identical(t, obj.Type())
}

func isMethodOnly(iface *types.Interface) bool {
	return !iface.Empty() && len(interfaceTermCount(iface)) == 0
}

func interfaceTermCount(iface *types.Interface) []types.Type {
	var terms []types.Type
	for i := 0; i < iface.NumEmbeddeds(); i++ {
		embedded := iface.EmbeddedType(i)
		if isComparable(embedded) {
			continue
		}
		switch v := embedded.(type) {
		case *types.Union:
			for j := 0; j < v.Len(); j++ {
				terms = append(terms, v.Term(j).Type())
			}
		case *types.Interface:
			terms = append(terms, interfaceTermCount(v)...)
		case *types.Named:
			if inner, ok := v.Underlying().(*types.Interface); ok {
				terms = append(terms, interfaceTermCount(inner)...)
			} else {
				terms = append(terms, v)
			}
		default:
			terms = append(terms, embedded)
		}
	}
	return terms
}
