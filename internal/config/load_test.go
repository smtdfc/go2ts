package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/smtdfc/go2ts/internal/config"
)

func TestLoadAndValidate(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "go2ts.yaml")
	src := `out: out/types.ts
includeVars: true
dateAs: Date
int64As: bigint
anyAs: any
optionalStyle: undefined
enumStyle: const-object
export: false
readonly: true
typeMappings:
  time.Time: Date
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Out != "out/types.ts" || !c.IncludeVars || c.DateAs != "Date" || c.Int64As != "bigint" {
		t.Fatalf("config = %+v", c)
	}
	if c.ExportEnabled() || !c.Readonly || c.EnumStyle != "const-object" {
		t.Fatalf("config = %+v", c)
	}
	if c.TypeMappings["time.Time"] != "Date" {
		t.Fatalf("type mappings = %v", c.TypeMappings)
	}
}

func TestDefaultsAndInvalidValues(t *testing.T) {
	t.Parallel()
	defaults := config.Default()
	if !defaults.ExportEnabled() || defaults.DateAs != "string" || defaults.Order != "source" {
		t.Fatalf("defaults = %+v", defaults)
	}
	for _, src := range []string{"dateAs: Moment\n", "int64As: float\n", "optionalStyle: maybe\n", "unknownKey: 1\n"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "go2ts.yaml")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := config.Load(path); err == nil {
			t.Errorf("expected error for %q", src)
		}
	}
}
