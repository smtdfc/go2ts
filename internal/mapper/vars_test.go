package mapper_test

import (
	"testing"

	"github.com/smtdfc/go2ts/internal/model"
)

func TestVars(t *testing.T) {
	t.Parallel()
	src := `package p
var (
	Name   = "go2ts"
	Numbers = []int{1, 2, 3}
	Mapping = map[string]int{"a": 1}
	StructLit = struct{ X int }{X: 1}
	Negative = -42
	True = true
	Fake = nil
)
`
	opt := defaultOptions()
	opt.IncludeVars = true
	files, diags := mapSource(t, src, opt)
	// nil in var declaration produces a warning; that is expected.
	if len(diags) > 2 {
		t.Fatalf("diagnostics: %v", diags)
	}
	decls := declarations(files[0])
	if got := decls["Name"].(model.Const).Value.Raw; got != `"go2ts"` {
		t.Fatalf("Name = %s", got)
	}
	if got := decls["Numbers"].(model.Const).Value.Raw; got != "[1, 2, 3]" {
		t.Fatalf("Numbers = %s", got)
	}
	if got := decls["Mapping"].(model.Const).Value.Raw; got != "{ \"a\": 1 }" {
		t.Fatalf("Mapping = %s", got)
	}
	if got := decls["StructLit"].(model.Const).Value.Raw; got != "{ X: 1 }" {
		t.Fatalf("StructLit = %s", got)
	}
	if got := decls["Fake"]; got != "" {
		t.Fatalf("Fake = %T", got)
	}
	if got := decls["Negative"].(model.Const).Value.Raw; got != "-42" {
		t.Fatalf("Negative = %s", got)
	}
	if got := decls["True"].(model.Const).Value.Raw; got != "true" {
		t.Fatalf("True = %s", got)
	}
	if _, ok := decls["Fake"]; ok {
		t.Fatal("nil var should not emit literal")
	}
}

func TestVarsNonEvaluable(t *testing.T) {
	t.Parallel()
	src := `package p
var Dynamic []byte
var External func() int
`
	opt := defaultOptions()
	opt.IncludeVars = true
	files, _ := mapSource(t, src, opt)
	decls := declarations(files[0])
	d1, ok := decls["Dynamic"].(model.DeclareConst)
	if !ok {
		t.Fatalf("Dynamic = %T", decls["Dynamic"])
	}
	if model.TypeKey(d1.Type) != "p:string" {
		t.Fatalf("Dynamic type = %s", model.TypeKey(d1.Type))
	}
	if _, ok := decls["External"]; !ok {
		t.Fatal("External missing")
	}
}

func TestVarsSkippedWithoutFlag(t *testing.T) {
	t.Parallel()
	src := "package p\nvar X = 1\n"
	files, _ := mapSource(t, src, defaultOptions())
	if len(files[0].Decls) != 0 {
		t.Fatalf("vars without --include-vars: %v", files[0].Decls)
	}
}
