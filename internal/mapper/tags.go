package mapper

import (
	"reflect"
	"strings"

	"github.com/smtdfc/go2ts/internal/model"
)

type FieldOverrides struct {
	Type        string
	Name        string
	Optional    bool
	SetOptional bool
	Readonly    bool
	Skip        bool
}

type TagInfo struct {
	Name     string
	HasName  bool
	Skip     bool
	Optional bool
	StringAs bool
	TS       FieldOverrides
}

func parseStructTag(raw, primary string) TagInfo {
	primary = strings.TrimSpace(primary)
	if primary == "" {
		primary = "json"
	}
	tag := reflect.StructTag(raw)

	value, ok := tag.Lookup(primary)
	if !ok && primary != "json" {
		value, ok = tag.Lookup("json")
	}
	info := parseTagValue(value, ok)

	if tsValue, ok := tag.Lookup("ts"); ok {
		info.TS = parseTSTag(tsValue)
	}
	return info
}

func parseTagValue(value string, ok bool) TagInfo {
	info := TagInfo{}
	if !ok {
		return info
	}
	parts := strings.Split(value, ",")
	if parts[0] == "-" {
		info.Skip = true
		return info
	}
	if parts[0] != "" {
		info.Name = parts[0]
		info.HasName = true
	}
	for _, option := range parts[1:] {
		switch option {
		case "omitempty", "omitzero":
			info.Optional = true
		case "string":
			info.StringAs = true
		}
	}
	return info
}

func parseTSTag(value string) FieldOverrides {
	var result FieldOverrides
	for _, token := range splitTagOptions(value) {
		switch {
		case token == "optional":
			result.Optional = true
			result.SetOptional = true
		case token == "required":
			result.Optional = false
			result.SetOptional = true
		case token == "readonly":
			result.Readonly = true
		case token == "-" || token == "skip":
			result.Skip = true
		case strings.HasPrefix(token, "type="):
			result.Type = strings.TrimPrefix(token, "type=")
		case strings.HasPrefix(token, "name="):
			result.Name = strings.TrimPrefix(token, "name=")
		}
	}
	return result
}

func splitTagOptions(value string) []string {
	var parts []string
	var current strings.Builder
	depth := 0
	quoted := byte(0)
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if quoted != 0 {
			current.WriteByte(ch)
			if ch == quoted && (i == 0 || value[i-1] != '\\') {
				quoted = 0
			}
			continue
		}
		switch ch {
		case '\'', '"', '`':
			quoted = ch
			current.WriteByte(ch)
		case '<', '(', '[', '{':
			depth++
			current.WriteByte(ch)
		case '>', ')', ']', '}':
			if depth > 0 {
				depth--
			}
			current.WriteByte(ch)
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(current.String()))
				current.Reset()
			} else {
				current.WriteByte(ch)
			}
		default:
			current.WriteByte(ch)
		}
	}
	if current.Len() > 0 {
		parts = append(parts, strings.TrimSpace(current.String()))
	}
	return parts
}

func fieldCase(name string, style model.FieldCase) string {
	switch style {
	case model.CaseLower:
		return strings.ToLower(name)
	case model.CasePascal:
		return upperFirst(name)
	case model.CaseCamel:
		if name == "" {
			return name
		}
		return strings.ToLower(name[:1]) + name[1:]
	case model.CaseSnake:
		var b strings.Builder
		for i, ch := range name {
			if i > 0 && ch >= 'A' && ch <= 'Z' && (name[i-1] < 'A' || name[i-1] > 'Z') {
				b.WriteByte('_')
			}
			b.WriteRune(ch)
		}
		return strings.ToLower(b.String())
	default:
		return name
	}
}

func upperFirst(name string) string {
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}
