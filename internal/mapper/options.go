package mapper

import "github.com/smtdfc/go2ts/internal/model"

type Options struct {
	Tag               string
	IncludeUnexported bool
	IncludeVars       bool
	DateAs            model.DateStyle
	Int64As           model.Int64Style
	AnyAs             model.AnyStyle
	Readonly          bool
	EnumStyle         model.EnumStyle
	Order             model.Order
	EmbedStyle        model.EmbedStyle
	FieldCase         model.FieldCase
	MethodOnly        model.MethodOnly
	TypeMappings      map[string]string
}

func DefaultOptions() Options {
	return Options{
		Tag:        "json",
		DateAs:     model.DateString,
		Int64As:    model.Int64Number,
		AnyAs:      model.AnyUnknown,
		EnumStyle:  model.EnumUnion,
		Order:      model.OrderSource,
		EmbedStyle: model.EmbedFlatten,
		FieldCase:  model.CaseOriginal,
		MethodOnly: model.MethodSkip,
	}
}
