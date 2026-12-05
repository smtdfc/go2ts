package config

import (
	"fmt"
	"strconv"
	"strings"
)

type yamlLine struct {
	indent int
	text   string
	number int
}

func parseYAML(src string) (map[string]any, error) {
	var lines []yamlLine
	for number, raw := range strings.Split(src, "\n") {
		raw = strings.TrimSuffix(raw, "\r")
		if strings.TrimSpace(raw) == "" || strings.HasPrefix(strings.TrimSpace(raw), "#") {
			continue
		}
		if strings.HasPrefix(raw, "\t") {
			return nil, fmt.Errorf("yaml line %d: tabs are not allowed for indentation", number+1)
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		text := stripComment(strings.TrimSpace(raw))
		if text == "" {
			continue
		}
		lines = append(lines, yamlLine{indent: indent, text: text, number: number + 1})
	}
	if len(lines) == 0 {
		return map[string]any{}, nil
	}
	value, err := parseBlock(lines, 0, lines[0].indent)
	if err != nil {
		return nil, err
	}
	result, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("yaml: top-level value must be a mapping")
	}
	return result, nil
}

func parseBlock(lines []yamlLine, pos, indent int) (any, error) {
	if pos >= len(lines) {
		return nil, nil
	}
	if strings.HasPrefix(lines[pos].text, "- ") || lines[pos].text == "-" {
		return parseList(lines, pos, indent)
	}
	result := map[string]any{}
	for pos < len(lines) {
		line := lines[pos]
		if line.indent < indent {
			break
		}
		if line.indent > indent {
			return nil, fmt.Errorf("yaml line %d: unexpected indentation", line.number)
		}
		if strings.HasPrefix(line.text, "- ") {
			return nil, fmt.Errorf("yaml line %d: list in mapping", line.number)
		}
		key, value, found := splitKeyValue(line.text)
		if !found {
			return nil, fmt.Errorf("yaml line %d: expected key: value", line.number)
		}
		pos++
		switch {
		case value != "":
			parsed, err := parseScalar(value)
			if err != nil {
				return nil, fmt.Errorf("yaml line %d: %w", line.number, err)
			}
			result[key] = parsed
		case pos < len(lines) && lines[pos].indent > indent:
			childIndent := lines[pos].indent
			child, err := parseBlock(lines, pos, childIndent)
			if err != nil {
				return nil, err
			}
			result[key] = child
			for pos < len(lines) && lines[pos].indent > line.indent {
				if lines[pos].indent != childIndent {
					return nil, fmt.Errorf("yaml line %d: unexpected indentation", lines[pos].number)
				}
				pos++
			}
			if pos < len(lines) && lines[pos].indent != line.indent {
				return nil, fmt.Errorf("yaml line %d: unexpected indentation", lines[pos].number)
			}
		default:
			result[key] = nil
		}
	}
	return result, nil
}

func parseList(lines []yamlLine, pos, indent int) ([]any, error) {
	var result []any
	for pos < len(lines) {
		line := lines[pos]
		if line.indent < indent {
			break
		}
		if line.indent > indent || !strings.HasPrefix(line.text, "-") {
			return nil, fmt.Errorf("yaml line %d: invalid list item", line.number)
		}
		item := strings.TrimSpace(strings.TrimPrefix(line.text, "-"))
		if item != "" {
			parsed, err := parseScalar(item)
			if err != nil {
				return nil, fmt.Errorf("yaml line %d: %w", line.number, err)
			}
			result = append(result, parsed)
		}
		pos++
	}
	return result, nil
}

func splitKeyValue(text string) (string, string, bool) {
	quoted := byte(0)
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if quoted != 0 {
			if ch == quoted {
				quoted = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quoted = ch
		} else if ch == ':' {
			key, err := parseScalar(strings.TrimSpace(text[:i]))
			if err != nil {
				return "", "", false
			}
			return fmt.Sprint(key), strings.TrimSpace(text[i+1:]), true
		}
	}
	return "", "", false
}

func parseScalar(text string) (any, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", nil
	}
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		var result []any
		for _, item := range splitInline(text[1 : len(text)-1]) {
			value, err := parseScalar(item)
			if err != nil {
				return nil, err
			}
			result = append(result, value)
		}
		return result, nil
	}
	if strings.HasPrefix(text, "{") && strings.HasSuffix(text, "}") {
		result := map[string]any{}
		for _, item := range splitInline(text[1 : len(text)-1]) {
			key, value, found := splitKeyValue(item)
			if !found {
				return nil, fmt.Errorf("invalid inline mapping %q", text)
			}
			parsed, err := parseScalar(value)
			if err != nil {
				return nil, err
			}
			result[key] = parsed
		}
		return result, nil
	}
	if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		return strconv.Unquote(text)
	}
	if len(text) >= 2 && text[0] == '\'' && text[len(text)-1] == '\'' {
		return strings.ReplaceAll(text[1:len(text)-1], "''", "'"), nil
	}
	switch text {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null", "~":
		return nil, nil
	}
	return text, nil
}

func splitInline(text string) []string {
	var parts []string
	depth := 0
	quoted := byte(0)
	start := 0
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if quoted != 0 {
			if ch == quoted {
				quoted = 0
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quoted = ch
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(text[start:i]))
				start = i + 1
			}
		}
	}
	if strings.TrimSpace(text[start:]) != "" {
		parts = append(parts, strings.TrimSpace(text[start:]))
	}
	return parts
}

func stripComment(text string) string {
	quoted := byte(0)
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if quoted != 0 {
			if ch == quoted {
				quoted = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quoted = ch
		} else if ch == '#' && (i == 0 || text[i-1] == ' ') {
			return strings.TrimSpace(text[:i])
		}
	}
	return text
}
