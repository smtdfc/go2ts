package model

type Enum struct {
	Name    string
	Members []EnumMember
	Style   EnumStyle
	Doc     string
}

type EnumMember struct {
	Name  string
	Value Literal
	Doc   string
}

type EnumStyle string

const (
	EnumUnion       EnumStyle = "union"
	EnumEnum        EnumStyle = "enum"
	EnumConstObject EnumStyle = "const-object"
)

func ParseEnumStyle(value string) (EnumStyle, bool) {
	switch EnumStyle(value) {
	case EnumUnion:
		return EnumUnion, true
	case EnumEnum:
		return EnumEnum, true
	case EnumConstObject:
		return EnumConstObject, true
	}
	return "", false
}
