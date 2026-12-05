package model

type Field struct {
	Name     string
	Type     Type
	Optional bool
	Readonly bool
	Doc      string
}

type TypeParam struct {
	Name       string
	Constraint Type
}
