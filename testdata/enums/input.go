package enums

type Level int

const (
	_ Level = iota
	Min
	Max
	Bit Level = 1 << iota
	Combo
)

//go2ts:enum=enum
type Color string

const (
	Red   Color = "red"
	Green Color = "green"
)
