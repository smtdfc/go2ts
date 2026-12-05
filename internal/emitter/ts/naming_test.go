package ts_test

import (
	"strings"
	"testing"

	"github.com/smtdfc/go2ts/internal/emitter/ts"
	"github.com/smtdfc/go2ts/internal/model"
)

func TestPropertyName(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"name":       "name",
		"foo-bar":    `"foo-bar"`,
		"default":    `"default"`,
		"1st":        `"1st"`,
		"_private":   "_private",
		"$ref":       "$ref",
		"":           `""`,
		"with space": `"with space"`,
	}
	for input, want := range cases {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			if got := ts.PropertyName(input); got != want {
				t.Fatalf("PropertyName(%q) = %q, want %q", input, got, want)
			}
		})
	}
}

func TestSplitImports(t *testing.T) {
	t.Parallel()
	files := []model.File{
		{Package: "api", Path: "example.com/p/api", Decls: []model.Decl{
			model.Interface{Name: "User"},
		}},
		{Package: "app", Path: "example.com/p/app", Decls: []model.Decl{
			model.Alias{Name: "ID", Type: model.Named{Name: "User", Pkg: "api", ImportPath: "example.com/p/api"}},
		}},
	}
	result := ts.EmitSplit(files, ts.Options{Export: true, OptionalStyle: model.OptionalQuestion})
	app := string(result["app.ts"])
	if want := "import type { User } from './api';"; !strings.Contains(app, want) {
		t.Fatalf("app.ts = %s, want %s", app, want)
	}
	index := string(result["index.ts"])
	if !strings.Contains(index, "export * from './api';") || !strings.Contains(index, "export * from './app';") {
		t.Fatalf("index.ts = %s", index)
	}
}
