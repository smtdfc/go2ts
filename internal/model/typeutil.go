package model

import "strconv"

func StringLiteralType(value string) Literal {
	return Literal{Raw: strconv.Quote(value), Kind: StringLiteral}
}

func NumberLiteralType(value string) Literal {
	return Literal{Raw: value, Kind: NumberLiteral}
}

func BoolLiteralType(value bool) Literal {
	return Literal{Raw: strconv.FormatBool(value), Kind: BoolLiteral}
}

func NullLiteralType() Literal {
	return Literal{Raw: "null", Kind: NullLiteral}
}

func TypeKey(t Type) string {
	switch v := t.(type) {
	case nil:
		return "<nil>"
	case Primitive:
		return "p:" + v.Name
	case Raw:
		return "r:" + v.Code
	case Named:
		key := "n:" + v.Pkg + "." + v.Name
		for _, arg := range v.Args {
			key += "<" + TypeKey(arg) + ">"
		}
		return key
	case Param:
		return "t:" + v.Name
	case Literal:
		return "l:" + v.Raw
	case Nullable:
		return "?(" + TypeKey(v.Elem) + ")"
	case Array:
		return "[](" + TypeKey(v.Elem) + ")"
	case Record:
		return "m(" + TypeKey(v.Key) + "," + TypeKey(v.Value) + ")"
	case Object:
		key := "o{"
		for _, f := range v.Fields {
			key += f.Name + ":" + TypeKey(f.Type) + ";"
		}
		return key + "}"
	case Union:
		return unionKey("|", v.Members)
	case Intersection:
		return unionKey("&", v.Members)
	default:
		return "<unknown>"
	}
}

func unionKey(sep string, members []Type) string {
	key := "("
	for i, member := range members {
		if i > 0 {
			key += sep
		}
		key += TypeKey(member)
	}
	return key + ")"
}

func Dedupe(types []Type) []Type {
	seen := make(map[string]bool, len(types))
	result := make([]Type, 0, len(types))
	for _, t := range types {
		key := TypeKey(t)
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, t)
	}
	return result
}

func IsNullish(t Type) bool {
	switch v := t.(type) {
	case Primitive:
		return v.Name == "null" || v.Name == "undefined"
	case Nullable:
		return true
	case Union:
		for _, member := range v.Members {
			if IsNullish(member) {
				return true
			}
		}
	}
	return false
}
