package model

type OptionalStyle string
type Int64Style string
type DateStyle string
type AnyStyle string
type Order string
type EmbedStyle string
type FieldCase string
type MethodOnly string

const (
	OptionalQuestion  OptionalStyle = "question"
	OptionalUndefined OptionalStyle = "undefined"
	OptionalNull      OptionalStyle = "null"
)

const (
	Int64Number Int64Style = "number"
	Int64String Int64Style = "string"
	Int64BigInt Int64Style = "bigint"
)

const (
	DateString DateStyle = "string"
	DateJS     DateStyle = "Date"
)

const (
	AnyUnknown AnyStyle = "unknown"
	AnyAny     AnyStyle = "any"
)

const (
	OrderSource       Order = "source"
	OrderAlphabetical Order = "alphabetical"
)

const (
	EmbedFlatten      EmbedStyle = "flatten"
	EmbedExtends      EmbedStyle = "extends"
	EmbedIntersection EmbedStyle = "intersection"
)

const (
	CaseOriginal FieldCase = "original"
	CaseLower    FieldCase = "lower"
	CaseCamel    FieldCase = "camel"
	CasePascal   FieldCase = "pascal"
	CaseSnake    FieldCase = "snake"
)

const (
	MethodSkip    MethodOnly = "skip"
	MethodUnknown MethodOnly = "unknown"
)
