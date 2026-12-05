package loader_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/smtdfc/go2ts/internal/diag"
	"github.com/smtdfc/go2ts/internal/loader"
)

func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/probe\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, src := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadSinglePackage(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{
		"a.go": "package probe\n\ntype User struct { ID int }\n",
		"b.go": "package probe\n\ntype Name string\n",
	})
	l := &loader.Loader{Dir: dir, Diag: &diag.Collector{}}
	pkgs, err := l.Load([]string{"."})
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 1 {
		t.Fatalf("got %d packages, want 1", len(pkgs))
	}
	if pkgs[0].Name != "probe" || len(pkgs[0].Syntax) != 2 {
		t.Fatalf("package = %s with %d files", pkgs[0].Name, len(pkgs[0].Syntax))
	}
	if pkgs[0].Types.Scope().Lookup("User") == nil {
		t.Fatal("User missing from type information")
	}
}

func TestLoadPatternRecursiveAndCrossPackage(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{
		"api/api.go":  "package api\n\ntype User struct { ID int }\n",
		"app/app.go":  "package app\n\nimport \"example.com/probe/api\"\n\ntype Result struct { User api.User }\n",
		"app/skip.go": "package app\n\ntype Skipped struct{}\n",
	})
	l := &loader.Loader{Dir: dir, Diag: &diag.Collector{}, Exclude: []string{"**/skip.go"}}
	pkgs, err := l.Load([]string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 2 {
		t.Fatalf("got %d packages, want 2", len(pkgs))
	}
	if pkgs[0].ImportPath != "example.com/probe/api" || pkgs[1].ImportPath != "example.com/probe/app" {
		t.Fatalf("unexpected package order: %v %v", pkgs[0].ImportPath, pkgs[1].ImportPath)
	}
	if len(pkgs[1].Syntax) != 1 {
		t.Fatalf("exclude glob did not apply: %d files", len(pkgs[1].Syntax))
	}
	if pkgs[1].Types.Scope().Lookup("Result") == nil {
		t.Fatal("Result missing from type information")
	}
}

func TestLoadFilesAndNoInput(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{
		"a.go": "package probe\n\ntype A struct{}\n",
		"b.go": "package probe\n\ntype B struct{}\n",
	})
	l := &loader.Loader{Dir: dir, Diag: &diag.Collector{}}
	if _, err := l.Load(nil); err == nil {
		t.Fatal("expected error for empty patterns")
	}
	pkgs, err := l.Load([]string{"a.go", "b.go"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 1 || len(pkgs[0].Syntax) != 2 {
		t.Fatalf("got %d packages / %d files", len(pkgs), len(pkgs[0].Syntax))
	}
}
