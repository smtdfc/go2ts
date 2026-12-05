package mapper_test

import (
	"testing"

	"github.com/smtdfc/go2ts/internal/model"
)

func TestStructTags(t *testing.T) {
	t.Parallel()
	src := `package p
type User struct {
	ID int ` + "`json:\"id\"`" + `
	Secret string ` + "`json:\"-\"`" + `
	Nickname string ` + "`json:\"nick,omitempty\"`" + `
	Deleted bool ` + "`json:\"deleted,omitzero\"`" + `
	Count int64 ` + "`json:\"count,string\"`" + `
	Raw string
	hidden string ` + "`json:\"hidden\"`" + `
	Alias string ` + "`ts:\"type=Foo,optional,readonly\"`" + `
	Dash string ` + "`json:\"foo-bar\"`" + `
}
`
	files, diags := mapSource(t, src, defaultOptions())
	if len(diags) > 0 {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	iface, ok := declarations(files[0])["User"].(model.Interface)
	if !ok {
		t.Fatalf("User is %T", declarations(files[0])["User"])
	}
	want := []model.Field{
		{Name: "id", Type: model.Primitive{Name: "number"}},
		{Name: "nick", Type: model.Primitive{Name: "string"}, Optional: true},
		{Name: "deleted", Type: model.Primitive{Name: "boolean"}, Optional: true},
		{Name: "count", Type: model.Primitive{Name: "string"}},
		{Name: "Raw", Type: model.Primitive{Name: "string"}},
		{Name: "hidden", Type: model.Primitive{Name: "string"}},
		{Name: "Alias", Type: model.Raw{Code: "Foo"}, Optional: true, Readonly: true},
		{Name: "foo-bar", Type: model.Primitive{Name: "string"}},
	}
	if len(iface.Fields) != len(want) {
		t.Fatalf("got %d fields, want %d: %+v", len(iface.Fields), len(want), iface.Fields)
	}
	for i, field := range want {
		if got := iface.Fields[i]; got.Name != field.Name || got.Optional != field.Optional || got.Readonly != field.Readonly || model.TypeKey(got.Type) != model.TypeKey(field.Type) {
			t.Errorf("field %d = %+v, want %+v", i, got, field)
		}
	}
}

func TestFieldCasingAndCustomTag(t *testing.T) {
	t.Parallel()
	src := `package p
type User struct {
	FirstName string ` + "`yaml:\"first_name\"`" + `
	LastName string
}
`
	opt := defaultOptions()
	opt.Tag = "yaml"
	opt.FieldCase = model.CaseSnake
	files, _ := mapSource(t, src, opt)
	iface := declarations(files[0])["User"].(model.Interface)
	if iface.Fields[0].Name != "first_name" {
		t.Fatalf("custom tag name = %q", iface.Fields[0].Name)
	}
	if iface.Fields[1].Name != "last_name" {
		t.Fatalf("field case = %q", iface.Fields[1].Name)
	}
}

func TestIncludeUnexported(t *testing.T) {
	t.Parallel()
	src := "package p\ntype User struct { hidden string; Shown int }\n"
	files, _ := mapSource(t, src, defaultOptions())
	iface := declarations(files[0])["User"].(model.Interface)
	if len(iface.Fields) != 1 || iface.Fields[0].Name != "Shown" {
		t.Fatalf("fields = %+v", iface.Fields)
	}
	opt := defaultOptions()
	opt.IncludeUnexported = true
	files, _ = mapSource(t, src, opt)
	iface = declarations(files[0])["User"].(model.Interface)
	if len(iface.Fields) != 2 {
		t.Fatalf("fields = %+v", iface.Fields)
	}
}
