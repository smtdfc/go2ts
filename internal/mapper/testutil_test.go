package mapper_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/smtdfc/go2ts/internal/diag"
	"github.com/smtdfc/go2ts/internal/loader"
	"github.com/smtdfc/go2ts/internal/mapper"
	"github.com/smtdfc/go2ts/internal/model"
)

func mapSources(t *testing.T, files map[string]string, opt mapper.Options) ([]model.File, []diag.Diagnostic) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/fixture\n\ngo 1.24\n"), 0o644); err != nil {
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
	collector := &diag.Collector{}
	l := &loader.Loader{Dir: dir, Diag: collector}
	pkgs, err := l.Load([]string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	return mapper.Map(pkgs, opt, collector), collector.All()
}

func mapSource(t *testing.T, src string, opt mapper.Options) ([]model.File, []diag.Diagnostic) {
	t.Helper()
	return mapSources(t, map[string]string{"main.go": src}, opt)
}

func defaultOptions() mapper.Options {
	return mapper.DefaultOptions()
}

func declarations(file model.File) map[string]model.Decl {
	result := map[string]model.Decl{}
	for _, decl := range file.Decls {
		result[declName(decl)] = decl
	}
	return result
}

func declName(decl model.Decl) string {
	switch v := decl.(type) {
	case model.Interface:
		return v.Name
	case model.Alias:
		return v.Name
	case model.Enum:
		return v.Name
	case model.Const:
		return v.Name
	case model.DeclareConst:
		return v.Name
	}
	return ""
}
