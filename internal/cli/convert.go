package cli

import (
	"os"

	"github.com/smtdfc/go2ts/internal/config"
	"github.com/smtdfc/go2ts/internal/diag"
	"github.com/smtdfc/go2ts/internal/emitter/ts"
	"github.com/smtdfc/go2ts/internal/loader"
	"github.com/smtdfc/go2ts/internal/mapper"
	"github.com/smtdfc/go2ts/internal/model"
)

type outputs struct {
	single []byte
	split  map[string][]byte
}

func convert(dir string, c *config.Config, patterns []string) (*outputs, []diag.Diagnostic, error) {
	collector := &diag.Collector{}
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, collector.All(), err
		}
		dir = wd
	}
	l := &loader.Loader{Dir: dir, Exclude: c.Exclude, Diag: collector}
	pkgs, err := l.Load(patterns)
	if err != nil {
		return nil, collector.All(), err
	}
	files := mapper.Map(pkgs, mapperOptions(c), collector)
	result := &outputs{}
	if c.Split {
		result.split = ts.EmitSplit(files, emitterOptions(c))
	} else {
		result.single = ts.Emit(files, emitterOptions(c))
	}
	return result, collector.All(), nil
}

func mapperOptions(c *config.Config) mapper.Options {
	opt := mapper.DefaultOptions()
	opt.Tag = c.Tag
	opt.IncludeUnexported = c.IncludeUnexported
	opt.IncludeVars = c.IncludeVars
	opt.Readonly = c.Readonly
	opt.EnumStyle = enumStyle(c.EnumStyle)
	opt.Order = model.Order(c.Order)
	opt.EmbedStyle = model.EmbedStyle(c.EmbedStyle)
	opt.FieldCase = model.FieldCase(c.FieldCase)
	opt.MethodOnly = model.MethodOnly(c.MethodOnly)
	opt.TypeMappings = c.TypeMappings

	switch c.DateAs {
	case "Date":
		opt.DateAs = model.DateJS
	case "string":
		opt.DateAs = model.DateString
	}
	switch c.Int64As {
	case "string":
		opt.Int64As = model.Int64String
	case "bigint":
		opt.Int64As = model.Int64BigInt
	case "number":
		opt.Int64As = model.Int64Number
	}
	if c.AnyAs == "any" {
		opt.AnyAs = model.AnyAny
	} else {
		opt.AnyAs = model.AnyUnknown
	}
	return opt
}

func emitterOptions(c *config.Config) ts.Options {
	return ts.Options{
		Export:        c.ExportEnabled(),
		OptionalStyle: model.OptionalStyle(c.OptionalStyle),
		EmbedStyle:    model.EmbedStyle(c.EmbedStyle),
	}
}

func enumStyle(value string) model.EnumStyle {
	if style, ok := model.ParseEnumStyle(value); ok {
		return style
	}
	return model.EnumUnion
}
