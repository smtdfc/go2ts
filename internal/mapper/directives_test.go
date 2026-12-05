package mapper_test

import (
	"strings"
	"testing"

	"github.com/smtdfc/go2ts/internal/mapper"
	"github.com/smtdfc/go2ts/internal/model"
)

func TestParseDirectives(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		text   string
		ignore bool
		typ    string
		nm     string
		enum   string
	}{
		{"ignore", "go2ts:ignore", true, "", "", ""},
		{"type", "go2ts:type Foo<T>", false, "Foo<T>", "", ""},
		{"name", "go2ts:name Bar", false, "", "Bar", ""},
		{"enum default", "go2ts:enum", false, "", "", "union"},
		{"enum style", "go2ts:enum=const-object", false, "", "", "const-object"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dirs := mapper.ParseDirectives(tc.text)
			if dirs.Ignore != tc.ignore || dirs.Type != tc.typ || dirs.Name != tc.nm {
				t.Fatalf("dirs = %+v", dirs)
			}
			if tc.enum != "" && (dirs.Enum == nil || *dirs.Enum != model.EnumStyle(tc.enum)) {
				t.Fatalf("enum = %v, want %s", dirs.Enum, tc.enum)
			}
		})
	}
}

func TestDocText(t *testing.T) {
	t.Parallel()
	doc := mapper.ExtractDoc("Hello\n//go2ts:ignore\nBlock")
	if strings.Contains(doc, "go2ts") {
		t.Fatalf("directive leaked into doc: %q", doc)
	}
	if !strings.Contains(doc, "Block") {
		t.Fatalf("doc = %q", doc)
	}
}
