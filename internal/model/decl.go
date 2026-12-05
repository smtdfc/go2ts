package model

type File struct {
	Package      string
	Path         string
	Decls        []Decl
	Placeholders []string
}

type Decl interface {
	isDecl()
}

type Interface struct {
	Name       string
	TypeParams []TypeParam
	Fields     []Field
	Extends    []Type
	Doc        string
}

type Alias struct {
	Name       string
	TypeParams []TypeParam
	Type       Type
	Doc        string
}

type Const struct {
	Name  string
	Value Literal
	Doc   string
}

type DeclareConst struct {
	Name string
	Type Type
	Doc  string
}

func (Interface) isDecl()    {}
func (Alias) isDecl()        {}
func (Enum) isDecl()         {}
func (Const) isDecl()        {}
func (DeclareConst) isDecl() {}
