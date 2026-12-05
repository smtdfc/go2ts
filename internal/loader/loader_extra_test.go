package loader_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/smtdfc/go2ts/internal/diag"
	"github.com/smtdfc/go2ts/internal/loader"
)

func TestLoadNonExistentPattern(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{"a.go": "package probe\n"})
	l := &loader.Loader{Dir: dir, Diag: &diag.Collector{}}
	_, err := l.Load([]string{"nonexistent/..."})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadExcludedPackage(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{
		"gen/a.go": "package gen\ntype A struct{}\n",
		"main.go":  "package probe\ntype M struct{}\n",
	})
	l := &loader.Loader{Dir: dir, Diag: &diag.Collector{}, Exclude: []string{"gen/*"}}
	pkgs, err := l.Load([]string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 1 || pkgs[0].Name != "probe" {
		t.Fatalf("packages = %d, first = %s", len(pkgs), pkgs[0].Name)
	}
}

func TestLoaderOptions(t *testing.T) {
	t.Parallel()
	dir := writeModule(t, map[string]string{"a.go": "package probe\n"})
	opts := loader.Options{Dir: dir, Diag: &diag.Collector{}}
	pkgs, err := opts.Load([]string{"."})
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 1 {
		t.Fatalf("got %d packages", len(pkgs))
	}
}

func TestLoadBrokenSource(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module probe\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package probe\nfunc broken( {"), 0o644); err != nil {
		t.Fatal(err)
	}
	diagCollector := &diag.Collector{}
	l := &loader.Loader{Dir: dir, Diag: diagCollector}
	pkgs, _ := l.Load([]string{"."})
	if len(pkgs) == 0 {
		t.Fatal("expected at least one package even with broken source")
	}
}
