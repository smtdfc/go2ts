package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/smtdfc/go2ts/internal/model"
)

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	values, err := parseYAML(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	c := Default()
	for key, value := range values {
		if err := c.set(key, value); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

func (c *Config) set(key string, value any) error {
	switch key {
	case "out":
		c.Out = asString(value)
	case "split":
		c.Split = asBool(value)
	case "exclude":
		c.Exclude = asStringList(value)
	case "includeUnexported":
		c.IncludeUnexported = asBool(value)
	case "includeVars":
		c.IncludeVars = asBool(value)
	case "dateAs":
		c.DateAs = asString(value)
	case "int64As":
		c.Int64As = asString(value)
	case "anyAs":
		c.AnyAs = asString(value)
	case "optionalStyle":
		c.OptionalStyle = asString(value)
	case "export":
		export := asBool(value)
		c.Export = &export
	case "readonly":
		c.Readonly = asBool(value)
	case "watch":
		c.Watch = asBool(value)
	case "tag":
		c.Tag = asString(value)
	case "enumStyle":
		c.EnumStyle = asString(value)
	case "order":
		c.Order = asString(value)
	case "embedStyle":
		c.EmbedStyle = asString(value)
	case "fieldCase":
		c.FieldCase = asString(value)
	case "methodOnly":
		c.MethodOnly = asString(value)
	case "typeMappings":
		c.TypeMappings = asStringMap(value)
	default:
		return fmt.Errorf("unknown key %q", key)
	}
	return nil
}

func (c *Config) Validate() error {
	checks := []struct {
		name  string
		value string
		valid func(string) bool
	}{
		{"dateAs", c.DateAs, func(v string) bool { _, ok := parseDate(v); return ok }},
		{"int64As", c.Int64As, func(v string) bool { _, ok := parseInt64(v); return ok }},
		{"anyAs", c.AnyAs, func(v string) bool { return v == "unknown" || v == "any" }},
		{"optionalStyle", c.OptionalStyle, func(v string) bool { _, ok := parseOptional(v); return ok }},
		{"enumStyle", c.EnumStyle, func(v string) bool { _, ok := model.ParseEnumStyle(v); return ok }},
		{"order", c.Order, func(v string) bool { return v == "source" || v == "alphabetical" }},
		{"embedStyle", c.EmbedStyle, func(v string) bool { return v == "flatten" || v == "extends" || v == "intersection" }},
		{"fieldCase", c.FieldCase, func(v string) bool {
			return v == "original" || v == "lower" || v == "camel" || v == "pascal" || v == "snake"
		}},
		{"methodOnly", c.MethodOnly, func(v string) bool { return v == "skip" || v == "unknown" }},
	}
	for _, check := range checks {
		if !check.valid(check.value) {
			return fmt.Errorf("invalid %s: %q", check.name, check.value)
		}
	}
	return nil
}

func parseDate(v string) (model.DateStyle, bool) {
	if v == "string" {
		return model.DateString, true
	}
	if v == "Date" {
		return model.DateJS, true
	}
	return "", false
}

func parseInt64(v string) (model.Int64Style, bool) {
	switch v {
	case "number":
		return model.Int64Number, true
	case "string":
		return model.Int64String, true
	case "bigint":
		return model.Int64BigInt, true
	}
	return "", false
}

func parseOptional(v string) (model.OptionalStyle, bool) {
	switch v {
	case "question":
		return model.OptionalQuestion, true
	case "undefined":
		return model.OptionalUndefined, true
	case "null":
		return model.OptionalNull, true
	}
	return "", false
}

func asString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func asBool(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		parsed, err := strconv.ParseBool(v)
		return err == nil && parsed
	}
	return false
}

func asStringList(value any) []string {
	switch v := value.(type) {
	case []any:
		result := make([]string, 0, len(v))
		for _, item := range v {
			result = append(result, asString(item))
		}
		return result
	case []string:
		return v
	case string:
		return []string{v}
	}
	return nil
}

func asStringMap(value any) map[string]string {
	result := map[string]string{}
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			result[key] = asString(item)
		}
	case map[string]string:
		for key, item := range v {
			result[key] = item
		}
	}
	return result
}
