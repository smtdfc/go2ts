package mapper_test

import (
	"testing"

	"github.com/smtdfc/go2ts/internal/model"
)

func TestBasicTypeMapping(t *testing.T) {
	t.Parallel()
	src := `package p
type A struct {
	B    bool
	Str  string
	I    int
	I8   int8
	I16  int16
	I32  int32
	I64  int64
	U    uint
	U8   uint8
	U16  uint16
	U32  uint32
	U64  uint64
	UPtr uintptr
	F32  float32
	F64  float64
	C    complex
	C128 complex128
	Nil  interface{}
}
`
	files, diags := mapSource(t, src, defaultOptions())
	if len(diags) < 2 {
		t.Fatalf("expected at least 2 diagnostics for complex types, got %v", diags)
	}
	iface := declarations(files[0])["A"].(model.Interface)
	want := map[string]string{
		"B": "p:boolean", "Str": "p:string", "I": "p:number", "I8": "p:number",
		"I16": "p:number", "I32": "p:number", "I64": "p:number", "U": "p:number",
		"U8": "p:number", "U16": "p:number", "U32": "p:number", "U64": "p:number",
		"UPtr": "p:number", "F32": "p:number", "F64": "p:number",
		"C": "p:unknown", "C128": "p:unknown", "Nil": "p:unknown",
	}
	for i, field := range iface.Fields {
		key := model.TypeKey(field.Type)
		if got, ok := want[field.Name]; !ok || got != key {
			t.Errorf("field %d (%s) = %s", i, field.Name, key)
		}
	}
}

func TestInt64AsConfigurations(t *testing.T) {
	t.Parallel()
	src := "package p\ntype A struct { I int64; U uint64 }\n"
	cases := map[string]string{
		"number": "p:number",
		"string": "p:string",
		"bigint": "p:bigint",
	}
	for style, wantKey := range cases {
		t.Run(style, func(t *testing.T) {
			t.Parallel()
			opt := defaultOptions()
			opt.Int64As = model.Int64Style(style)
			files, _ := mapSource(t, src, opt)
			iface := declarations(files[0])["A"].(model.Interface)
			for _, field := range iface.Fields {
				if got := model.TypeKey(field.Type); got != wantKey {
					t.Fatalf("field %s = %s, want %s", field.Name, got, wantKey)
				}
			}
		})
	}
}

func TestStdlibTypeMappings(t *testing.T) {
	t.Parallel()
	src := `package p
import (
	"time"
	"encoding/json"
)
type A struct {
	T     time.Time
	D     time.Duration
	RM    json.RawMessage
	N     json.Number
	Bytes []byte
}
`
	files, _ := mapSource(t, src, defaultOptions())
	iface := declarations(files[0])["A"].(model.Interface)
	want := map[string]string{
		"T": "p:string", "D": "p:number", "RM": "p:unknown",
		"N": "(p:number|p:string)", "Bytes": "p:string",
	}
	for _, field := range iface.Fields {
		if got := model.TypeKey(field.Type); got != want[field.Name] {
			t.Errorf("field %s = %s, want %s", field.Name, got, want[field.Name])
		}
	}
}

func TestDateAs(t *testing.T) {
	t.Parallel()
	src := "package p\nimport \"time\"\ntype A struct { T time.Time }\n"
	opt := defaultOptions()
	opt.DateAs = model.DateJS
	files, _ := mapSource(t, src, opt)
	iface := declarations(files[0])["A"].(model.Interface)
	if got := model.TypeKey(iface.Fields[0].Type); got != "n:Date.Date" {
		t.Fatalf("field = %s, want Date", got)
	}
}

func TestPointerToPointer(t *testing.T) {
	t.Parallel()
	src := "package p\ntype A struct { P **string }\n"
	files, _ := mapSource(t, src, defaultOptions())
	iface := declarations(files[0])["A"].(model.Interface)
	want := "?(?(p:string))"
	if got := model.TypeKey(iface.Fields[0].Type); got != want {
		t.Fatalf("field = %s, want %s", got, want)
	}
}

func TestTypeMappingOverride(t *testing.T) {
	t.Parallel()
	src := "package p\nimport \"time\"\ntype A struct { T time.Time }\n"
	opt := defaultOptions()
	opt.TypeMappings = map[string]string{"time.Time": "string"}
	files, _ := mapSource(t, src, opt)
	iface := declarations(files[0])["A"].(model.Interface)
	if got := model.TypeKey(iface.Fields[0].Type); got != "r:string" {
		t.Fatalf("field = %s, want raw string", got)
	}
}

func TestMarshalerTypes(t *testing.T) {
	t.Parallel()
	src := `package p
type Money struct{ Cents int }
func (m Money) MarshalJSON() ([]byte, error) { return nil, nil }
type A struct { M Money }
`
	files, _ := mapSource(t, src, defaultOptions())
	iface := declarations(files[0])["A"].(model.Interface)
	if got := model.TypeKey(iface.Fields[0].Type); got != "p:string" {
		t.Fatalf("marshaler field = %s, want string", got)
	}
}

func TestNamedMapKeys(t *testing.T) {
	t.Parallel()
	src := `package p
type ID string
type A struct { M map[ID]int }
`
	files, _ := mapSource(t, src, defaultOptions())
	iface := declarations(files[0])["A"].(model.Interface)
	want := "m(n:p.ID,p:number)"
	if got := model.TypeKey(iface.Fields[0].Type); got != want {
		t.Fatalf("field = %s, want %s", got, want)
	}
}

func TestAnyAsConfigurations(t *testing.T) {
	t.Parallel()
	src := "package p\ntype A struct { X interface{} }\n"
	cases := map[string]string{"unknown": "p:unknown", "any": "p:any"}
	for style, wantKey := range cases {
		t.Run(style, func(t *testing.T) {
			t.Parallel()
			opt := defaultOptions()
			opt.AnyAs = model.AnyStyle(style)
			files, _ := mapSource(t, src, opt)
			iface := declarations(files[0])["A"].(model.Interface)
			if got := model.TypeKey(iface.Fields[0].Type); got != wantKey {
				t.Fatalf("field = %s, want %s", got, wantKey)
			}
		})
	}
}
