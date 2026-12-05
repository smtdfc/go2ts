package model

type Type interface {
	isType()
}

type Primitive struct {
	Name string
}

type Raw struct {
	Code string
}

type Named struct {
	Name       string
	Args       []Type
	Pkg        string
	ImportPath string
}

type Param struct {
	Name string
}

type Literal struct {
	Raw  string
	Kind LiteralKind
}

type Nullable struct {
	Elem Type
}

type Array struct {
	Elem Type
}

type Record struct {
	Key   Type
	Value Type
}

type Object struct {
	Fields []Field
}

type Union struct {
	Members []Type
}

type Intersection struct {
	Members []Type
}

type LiteralKind uint8

const (
	StringLiteral LiteralKind = iota
	NumberLiteral
	BoolLiteral
	NullLiteral
)

func (Primitive) isType()    {}
func (Raw) isType()          {}
func (Named) isType()        {}
func (Param) isType()        {}
func (Literal) isType()      {}
func (Nullable) isType()     {}
func (Array) isType()        {}
func (Record) isType()       {}
func (Object) isType()       {}
func (Union) isType()        {}
func (Intersection) isType() {}
