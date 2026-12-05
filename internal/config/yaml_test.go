package config

import (
	"fmt"
	"reflect"
	"testing"
)

func TestParseYAML(t *testing.T) {
	t.Parallel()
	src := `
out: dist/types.ts
split: true
exclude:
  - "**/*.gen.go"
  - "mock_*.go"
typeMappings:
  time.Time: "string"
  example.com/p.ID: "string | number"
optionalStyle: undefined
export: false
`
	got, err := parseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"out":           "dist/types.ts",
		"split":         true,
		"exclude":       []any{"**/*.gen.go", "mock_*.go"},
		"typeMappings":  map[string]any{"time.Time": "string", "example.com/p.ID": "string | number"},
		"optionalStyle": "undefined",
		"export":        false,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseYAML() = %#v, want %#v", got, want)
	}
}

func TestParseYAMLErrors(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"tab":    "out:\n\tvalue: 1\n",
		"nokey":  "just a value\n",
		"nested": "out:\n    bad: 1\n  other: 2\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := parseYAML(src); err == nil {
				t.Fatalf("expected error for %q", src)
			}
		})
	}
}

func TestParseScalar(t *testing.T) {
	t.Parallel()
	cases := []struct {
		input string
		want  string
	}{
		{`"hello world"`, "hello world"},
		{`'it''s'`, "it's"},
		{`# comment`, "# comment"},
		{`[a, b]`, "[a b]"},
	}
	for _, tc := range cases {
		got, err := parseScalar(tc.input)
		if err != nil {
			t.Fatalf("parseScalar(%q): %v", tc.input, err)
		}
		if fmt.Sprint(got) != tc.want {
			t.Errorf("parseScalar(%q) = %v, want %q", tc.input, got, tc.want)
		}
	}
}
