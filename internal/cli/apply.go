package cli

import (
	"os"

	"github.com/smtdfc/go2ts/internal/config"
)

func loadConfig(path string) (*config.Config, error) {
	if path != "" {
		return config.Load(path)
	}
	if _, err := os.Stat("go2ts.yaml"); err == nil {
		return config.Load("go2ts.yaml")
	}
	result := config.Default()
	return &result, nil
}

func (f *flags) apply(c *config.Config) {
	if f.changed("out") {
		c.Out = f.out
	}
	if f.changed("split") {
		c.Split = f.split
	}
	if f.changed("exclude") {
		c.Exclude = append(c.Exclude, f.exclude...)
	}
	if f.changed("include-unexported") {
		c.IncludeUnexported = f.includeUnexported
	}
	if f.changed("include-vars") {
		c.IncludeVars = f.includeVars
	}
	if f.changed("date-as") {
		c.DateAs = f.dateAs
	}
	if f.changed("int64-as") {
		c.Int64As = f.int64As
	}
	if f.changed("any-as") {
		c.AnyAs = f.anyAs
	}
	if f.changed("optional-style") {
		c.OptionalStyle = f.optionalStyle
	}
	if f.changed("export") {
		export := f.export
		c.Export = &export
	}
	if f.changed("readonly") {
		c.Readonly = f.readonly
	}
	if f.changed("watch") {
		c.Watch = f.watch
	}
	if f.changed("tag") {
		c.Tag = f.tag
	}
	if f.changed("enum-style") {
		c.EnumStyle = f.enumStyle
	}
	if f.changed("order") {
		c.Order = f.order
	}
	if f.changed("embed-style") {
		c.EmbedStyle = f.embedStyle
	}
	if f.changed("field-case") {
		c.FieldCase = f.fieldCase
	}
	if f.changed("method-only") {
		c.MethodOnly = f.methodOnly
	}
}
