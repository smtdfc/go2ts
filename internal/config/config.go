package config

type Config struct {
	Dir               string            `yaml:"-"`
	Out               string            `yaml:"out"`
	Split             bool              `yaml:"split"`
	Exclude           []string          `yaml:"exclude"`
	IncludeUnexported bool              `yaml:"includeUnexported"`
	IncludeVars       bool              `yaml:"includeVars"`
	DateAs            string            `yaml:"dateAs"`
	Int64As           string            `yaml:"int64As"`
	AnyAs             string            `yaml:"anyAs"`
	OptionalStyle     string            `yaml:"optionalStyle"`
	Export            *bool             `yaml:"export"`
	Readonly          bool              `yaml:"readonly"`
	Watch             bool              `yaml:"watch"`
	Tag               string            `yaml:"tag"`
	EnumStyle         string            `yaml:"enumStyle"`
	Order             string            `yaml:"order"`
	EmbedStyle        string            `yaml:"embedStyle"`
	FieldCase         string            `yaml:"fieldCase"`
	MethodOnly        string            `yaml:"methodOnly"`
	TypeMappings      map[string]string `yaml:"typeMappings"`
}

func Default() Config {
	export := true
	return Config{
		DateAs:        "string",
		Int64As:       "number",
		AnyAs:         "unknown",
		OptionalStyle: "question",
		Export:        &export,
		EnumStyle:     "union",
		Order:         "source",
		EmbedStyle:    "flatten",
		FieldCase:     "original",
		MethodOnly:    "skip",
	}
}

func (c *Config) ExportEnabled() bool {
	return c.Export == nil || *c.Export
}
