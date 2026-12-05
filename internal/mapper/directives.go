package mapper

import (
	"go/ast"
	"strings"

	"github.com/smtdfc/go2ts/internal/model"
)

func parseDirectives(groups ...*ast.CommentGroup) Directives {
	var result Directives
	for _, group := range groups {
		if group == nil {
			continue
		}
		for _, comment := range group.List {
			applyDirective(&result, comment.Text)
		}
	}
	return result
}

type Directives struct {
	Ignore bool
	Type   string
	Name   string
	Enum   *model.EnumStyle
}

func ParseDirectives(text string) Directives {
	var result Directives
	applyDirective(&result, text)
	return result
}

func ExtractDoc(groups ...string) string {
	var lines []string
	for _, group := range groups {
		for _, comment := range strings.Split(group, "\n") {
			text := strings.TrimSpace(comment)
			if text == "" || strings.Contains(text, "go2ts:") {
				continue
			}
			lines = append(lines, text)
		}
	}
	return strings.Join(lines, "\n")
}

func applyDirective(result *Directives, text string) {
	text = strings.TrimPrefix(text, "//")
	text = strings.TrimPrefix(text, "/*")
	text = strings.TrimSuffix(text, "*/")
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "go2ts:") {
		return
	}
	body := strings.TrimSpace(strings.TrimPrefix(text, "go2ts:"))
	name, value, found := strings.Cut(body, " ")
	if !found {
		name, value, _ = strings.Cut(body, "=")
	}
	value = strings.TrimSpace(value)
	switch name {
	case "ignore":
		result.Ignore = true
	case "type":
		result.Type = value
	case "name":
		result.Name = value
	case "enum":
		style := model.EnumUnion
		if value != "" {
			if parsed, ok := model.ParseEnumStyle(value); ok {
				style = parsed
			}
		}
		result.Enum = &style
	}
}

func docText(groups ...*ast.CommentGroup) string {
	var lines []string
	for _, group := range groups {
		if group == nil {
			continue
		}
		for _, comment := range group.List {
			text := strings.TrimPrefix(comment.Text, "//")
			text = strings.TrimPrefix(text, "/*")
			text = strings.TrimSuffix(text, "*/")
			text = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(text), "*"))
			if text == "" || strings.HasPrefix(text, "go2ts:") || strings.HasPrefix(text, "go:") {
				continue
			}
			lines = append(lines, strings.TrimSpace(text))
		}
	}
	return strings.Join(lines, "\n")
}
