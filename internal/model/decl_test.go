package model_test

import (
	"testing"

	"github.com/smtdfc/go2ts/internal/model"
)

func TestParseEnumStyle(t *testing.T) {
	t.Parallel()

	cases := map[string]model.EnumStyle{
		"union":        model.EnumUnion,
		"enum":         model.EnumEnum,
		"const-object": model.EnumConstObject,
	}
	for input, want := range cases {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			got, ok := model.ParseEnumStyle(input)
			if !ok || got != want {
				t.Fatalf("ParseEnumStyle(%q) = %q, %v", input, got, ok)
			}
		})
	}
	if _, ok := model.ParseEnumStyle("bogus"); ok {
		t.Fatal("ParseEnumStyle accepted an invalid style")
	}
}

func TestDeclImplementsInterface(t *testing.T) {
	t.Parallel()

	var decls = []model.Decl{
		model.Interface{Name: "A"},
		model.Alias{Name: "B"},
		model.Enum{Name: "C"},
		model.Const{Name: "D"},
		model.DeclareConst{Name: "E"},
	}
	file := model.File{Package: "p", Decls: decls}
	if len(file.Decls) != 5 {
		t.Fatalf("got %d declarations, want 5", len(file.Decls))
	}
}
