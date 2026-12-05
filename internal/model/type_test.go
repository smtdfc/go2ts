package model_test

import (
	"testing"

	"github.com/smtdfc/go2ts/internal/model"
)

func TestTypeKey(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		typ  model.Type
		want string
	}{
		{"primitive", model.Primitive{Name: "string"}, "p:string"},
		{"named with args", model.Named{Name: "Page", Pkg: "api", Args: []model.Type{model.Primitive{Name: "number"}}}, "n:api.Page<p:number>"},
		{"nullable", model.Nullable{Elem: model.Named{Name: "User"}}, "?(n:.User)"},
		{"union", model.Union{Members: []model.Type{model.Primitive{Name: "string"}, model.Primitive{Name: "number"}}}, "(p:string|p:number)"},
		{"object", model.Object{Fields: []model.Field{{Name: "id", Type: model.Primitive{Name: "number"}}}}, "o{id:p:number;}"},
		{"nil", nil, "<nil>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := model.TypeKey(tc.typ); got != tc.want {
				t.Fatalf("TypeKey() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDedupe(t *testing.T) {
	t.Parallel()

	got := model.Dedupe([]model.Type{
		model.Primitive{Name: "number"},
		model.Primitive{Name: "number"},
		model.Primitive{Name: "string"},
		model.Named{Name: "Number"},
		model.Named{Name: "Number"},
	})
	if len(got) != 3 {
		t.Fatalf("Dedupe() returned %d types, want 3: %v", len(got), got)
	}
}

func TestLiteralConstructors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		got  model.Literal
		want string
	}{
		{model.StringLiteralType("a\"b"), `"a\"b"`},
		{model.NumberLiteralType("1.5"), "1.5"},
		{model.BoolLiteralType(true), "true"},
		{model.NullLiteralType(), "null"},
	}
	for _, tc := range cases {
		if tc.got.Raw != tc.want {
			t.Errorf("literal = %q, want %q", tc.got.Raw, tc.want)
		}
	}
}

func TestIsNullish(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		typ  model.Type
		want bool
	}{
		{"nullable", model.Nullable{Elem: model.Primitive{Name: "string"}}, true},
		{"null primitive", model.Primitive{Name: "null"}, true},
		{"union with undefined", model.Union{Members: []model.Type{model.Primitive{Name: "string"}, model.Primitive{Name: "undefined"}}}, true},
		{"plain", model.Primitive{Name: "string"}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := model.IsNullish(tc.typ); got != tc.want {
				t.Fatalf("IsNullish() = %v, want %v", got, tc.want)
			}
		})
	}
}
