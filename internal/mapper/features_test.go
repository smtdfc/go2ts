package mapper_test

import (
	"strings"
	"testing"

	"github.com/smtdfc/go2ts/internal/model"
)

func TestGenericsAndConstraints(t *testing.T) {
	t.Parallel()
	src := `package p
type Number interface { ~int | ~float64 }
type Page[T any, K comparable] struct {
	Items []T
	ByKey map[K]T
}
type Pair[K comparable, V any] struct { Key K; Value V }
type Result struct { Page Page[string, int] }
`
	files, diags := mapSource(t, src, defaultOptions())
	if len(diags) > 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	decls := declarations(files[0])
	number, ok := decls["Number"].(model.Alias)
	if !ok || model.TypeKey(number.Type) != "p:number" {
		t.Fatalf("Number = %#v", decls["Number"])
	}
	page, ok := decls["Page"].(model.Interface)
	if !ok {
		t.Fatalf("Page = %T", decls["Page"])
	}
	wantParams := []model.TypeParam{{Name: "T"}, {Name: "K", Constraint: model.Union{Members: []model.Type{
		model.Primitive{Name: "string"}, model.Primitive{Name: "number"},
	}}}}
	if len(page.TypeParams) != 2 || model.TypeKey(page.TypeParams[1].Constraint) != model.TypeKey(wantParams[1].Constraint) {
		t.Fatalf("type params = %+v", page.TypeParams)
	}
	if page.Fields[0].Name != "Items" || model.TypeKey(page.Fields[0].Type) != "[](t:T)" {
		t.Fatalf("Items = %+v", page.Fields[0])
	}
	if model.TypeKey(page.Fields[1].Type) != "m(t:K,t:T)" {
		t.Fatalf("ByKey = %+v", page.Fields[1])
	}
	result := decls["Result"].(model.Interface)
	want := model.TypeKey(model.Named{Name: "Page", Pkg: "p", ImportPath: "example.com/fixture", Args: []model.Type{model.Primitive{Name: "string"}, model.Primitive{Name: "number"}}})
	if got := model.TypeKey(result.Fields[0].Type); got != want {
		t.Fatalf("instantiated generic = %s, want %s", got, want)
	}
}

func TestUnionConstraintInterfaces(t *testing.T) {
	t.Parallel()
	src := `package p
type Text interface { ~string | ~[]byte }
type Mixed interface { ~int | ~string }
type Methods interface { String() string }
`
	files, diags := mapSource(t, src, defaultOptions())
	found := false
	for _, d := range diags {
		if strings.Contains(d.Message, "Methods") {
			found = true
		}
	}
	if found {
		t.Fatalf("method-only interface should be skipped without warning: %v", diags)
	}
	decls := declarations(files[0])
	if got := model.TypeKey(decls["Text"].(model.Alias).Type); got != "p:string" {
		t.Fatalf("Text = %s", got)
	}
	if got := model.TypeKey(decls["Mixed"].(model.Alias).Type); got != "(p:number|p:string)" {
		t.Fatalf("Mixed = %s", got)
	}
	if _, ok := decls["Methods"]; ok {
		t.Fatal("method-only interface should be skipped")
	}
}

func TestEnumsAndConsts(t *testing.T) {
	t.Parallel()
	src := `package p
type Level int
const (
	_ Level = iota
	Low Level = iota
	Mid Level = iota
	High Level = 1 << iota
	End Level = High | Mid
)
const Name = "go2ts"
const Flag = true
`
	files, diags := mapSource(t, src, defaultOptions())
	if len(diags) > 0 {
		t.Fatalf("diagnostics: %v", diags)
	}
	decls := declarations(files[0])
	enum, ok := decls["Level"].(model.Enum)
	if !ok {
		t.Fatalf("Level = %T", decls["Level"])
	}
	want := []string{"1", "2", "8", "10"}
	if len(enum.Members) != len(want) {
		t.Fatalf("members = %+v", enum.Members)
	}
	for i, value := range want {
		if enum.Members[i].Value.Raw != value {
			t.Errorf("member %d = %s, want %s", i, enum.Members[i].Value.Raw, value)
		}
	}
	if got := decls["Name"].(model.Const).Value.Raw; got != `"go2ts"` {
		t.Fatalf("Name = %s", got)
	}
	if got := decls["Flag"].(model.Const).Value.Raw; got != "true" {
		t.Fatalf("Flag = %s", got)
	}
}

func TestEmbeddedStructs(t *testing.T) {
	t.Parallel()
	src := `package p
type Base struct {
	ID int ` + "`json:\"id\"`" + `
	Secret string ` + "`json:\"-\"`" + `
}
type Derived struct { Base; Name string }
type Tagged struct { B Base ` + "`json:\"base\"`" + ` }
type Conflict struct { Base; ID string ` + "`json:\"id\"`" + ` }
`
	files, diags := mapSource(t, src, defaultOptions())
	if len(diags) == 0 {
		t.Fatal("expected conflict warning")
	}
	decls := declarations(files[0])
	derived := decls["Derived"].(model.Interface)
	if len(derived.Fields) != 2 || derived.Fields[0].Name != "id" || derived.Fields[1].Name != "Name" {
		t.Fatalf("Derived = %+v", derived.Fields)
	}
	tagged := decls["Tagged"].(model.Interface)
	if len(tagged.Fields) != 1 || tagged.Fields[0].Name != "base" || model.TypeKey(tagged.Fields[0].Type) != "n:p.Base" {
		t.Fatalf("Tagged = %+v", tagged.Fields)
	}
	conflict := decls["Conflict"].(model.Interface)
	if len(conflict.Fields) != 1 || model.TypeKey(conflict.Fields[0].Type) != "p:string" {
		t.Fatalf("Conflict = %+v", conflict.Fields)
	}
}

func TestEmbedExtends(t *testing.T) {
	t.Parallel()
	src := "package p\ntype Base struct { ID int }\ntype Derived struct { Base; Name string }\n"
	opt := defaultOptions()
	opt.EmbedStyle = model.EmbedExtends
	files, _ := mapSource(t, src, opt)
	derived := declarations(files[0])["Derived"].(model.Interface)
	if len(derived.Extends) != 1 || model.TypeKey(derived.Extends[0]) != "n:p.Base" {
		t.Fatalf("extends = %+v", derived.Extends)
	}
	if len(derived.Fields) != 1 || derived.Fields[0].Name != "Name" {
		t.Fatalf("fields = %+v", derived.Fields)
	}
}

func TestDirectives(t *testing.T) {
	t.Parallel()
	src := `package p
//go2ts:ignore
type Hidden struct{}
//go2ts:name Renamed
type Original struct { X int }
//go2ts:type Record<string, number>
type Override struct{}
//go2ts:enum=enum
type Kind string
const ( A Kind = "a"; B Kind = "b" )
`
	files, _ := mapSource(t, src, defaultOptions())
	decls := declarations(files[0])
	if _, ok := decls["Hidden"]; ok {
		t.Fatal("ignore directive did not apply")
	}
	if _, ok := decls["Renamed"]; !ok {
		t.Fatalf("name directive did not apply: %v", decls)
	}
	if got := model.TypeKey(decls["Override"].(model.Alias).Type); got != "r:Record<string, number>" {
		t.Fatalf("type directive = %s", got)
	}
	if got := decls["Kind"].(model.Enum).Style; got != model.EnumEnum {
		t.Fatalf("enum directive = %s", got)
	}
}

func TestCrossPackageAndPlaceholders(t *testing.T) {
	t.Parallel()
	files, diags := mapSources(t, map[string]string{
		"api/api.go": "package api\ntype User struct { ID int }\n",
		"app/app.go": "package app\nimport \"example.com/fixture/api\"\nimport \"net/url\"\ntype Result struct { User api.User; URL url.URL }\n",
	}, defaultOptions())
	if len(diags) > 0 {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	app := files[1]
	result := declarations(app)["Result"].(model.Interface)
	if got := result.Fields[0].Type.(model.Named).ImportPath; got != "example.com/fixture/api" {
		t.Fatalf("cross-package import path = %q", got)
	}
	if len(app.Placeholders) != 1 || app.Placeholders[0] != "URL" {
		t.Fatalf("placeholders = %v", app.Placeholders)
	}
}

func TestUnsupportedTypesWarn(t *testing.T) {
	t.Parallel()
	src := "package p\ntype Bad struct { C chan int; F func() string }\n"
	files, diags := mapSource(t, src, defaultOptions())
	if len(diags) != 2 {
		t.Fatalf("diagnostics = %v", diags)
	}
	for _, d := range diags {
		if !strings.Contains(d.Message, "unsupported Go type") || !d.Pos.IsValid() {
			t.Fatalf("bad diagnostic: %v", d)
		}
	}
	iface := declarations(files[0])["Bad"].(model.Interface)
	for _, field := range iface.Fields {
		if model.TypeKey(field.Type) != "p:unknown" {
			t.Fatalf("field %s = %s", field.Name, model.TypeKey(field.Type))
		}
	}
}
