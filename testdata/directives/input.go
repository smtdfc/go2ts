package directives

//go2ts:ignore
type Hidden struct{}

//go2ts:name Renamed
type Original struct {
	X int
}

//go2ts:type Record<string, number>
type Override struct{}

//go2ts:enum=const-object
type Kind string

const (
	A Kind = "a"
	B Kind = "b"
)
