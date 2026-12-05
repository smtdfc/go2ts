package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smtdfc/go2ts/internal/cli"
)

func writeFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/cli\n\ngo 1.24\n"), 0o644); err != nil {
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

func run(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := (&cli.Runner{Dir: dir, Stdout: &stdout, Stderr: &stderr}).Run(args)
	return stdout.String(), stderr.String(), code
}

func TestFlagConfigDefaultPrecedence(t *testing.T) {
	t.Parallel()
	dir := writeFixture(t, map[string]string{
		"main.go":    "package p\nimport \"time\"\ntype Item struct { At time.Time }\n",
		"go2ts.yaml": "dateAs: Date\n",
	})
	stdout, stderr, code := run(t, dir, ".")
	if code != 0 || stderr != "" {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "At: Date;") {
		t.Fatalf("config was not applied: %s", stdout)
	}
	stdout, _, code = run(t, dir, "--date-as=string", ".")
	if code != 0 || !strings.Contains(stdout, "At: string;") {
		t.Fatalf("flag did not override config: %s", stdout)
	}
	stdout, _, code = run(t, dir, "--config=missing.yaml", ".")
	if code != 1 {
		t.Fatalf("missing config exit code = %d", code)
	}
}

func TestOutputFileAndSplit(t *testing.T) {
	t.Parallel()
	dir := writeFixture(t, map[string]string{
		"api/api.go": "package api\ntype User struct { ID int }\n",
		"app/app.go": "package app\nimport \"example.com/cli/api\"\ntype Result struct { User api.User }\n",
	})
	stdout, stderr, code := run(t, dir, "--out=types.ts", "./...")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	content, err := os.ReadFile(filepath.Join(dir, "types.ts"))
	if err != nil || !strings.Contains(string(content), "interface User") {
		t.Fatalf("single output = %q, err = %v", content, err)
	}
	_, stderr, code = run(t, dir, "--split", "--out=out", "./...")
	if code != 0 || stderr != "" {
		t.Fatalf("split: code=%d stderr=%q", code, stderr)
	}
	for _, name := range []string{"api.ts", "app.ts", "index.ts"} {
		if _, err := os.Stat(filepath.Join(dir, "out", name)); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
	}
	app, _ := os.ReadFile(filepath.Join(dir, "out", "app.ts"))
	if !strings.Contains(string(app), "import type { User } from './api';") {
		t.Fatalf("split import missing: %s", app)
	}
}

func TestExcludeAndVars(t *testing.T) {
	t.Parallel()
	dir := writeFixture(t, map[string]string{
		"main.go":     "package p\ntype Kept struct{}\n",
		"skip.gen.go": "package p\ntype Skipped struct{}\n",
		"vars.go":     "package p\nvar Name = \"go2ts\"\nvar Dynamic = Name\n",
	})
	stdout, stderr, code := run(t, dir, "--exclude=*.gen.go", "--include-vars", ".")
	if code != 0 || stderr != "" {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	if strings.Contains(stdout, "Skipped") || !strings.Contains(stdout, "Kept") {
		t.Fatalf("exclude failed: %s", stdout)
	}
	if !strings.Contains(stdout, `export const Name = "go2ts" as const;`) {
		t.Fatalf("var literal missing: %s", stdout)
	}
	if !strings.Contains(stdout, "export declare const Dynamic: string;") {
		t.Fatalf("declare var missing: %s", stdout)
	}
}

func TestCLIErrorCodesAndDiagnostics(t *testing.T) {
	t.Parallel()
	dir := writeFixture(t, map[string]string{
		"main.go": "package p\ntype Bad struct { C chan int; F func() }\n",
	})
	stdout, stderr, code := run(t, dir, ".")
	if code != 0 {
		t.Fatalf("unsupported types should warn, not fail: %d %s", code, stderr)
	}
	if !strings.Contains(stderr, "unsupported Go type") || !strings.Contains(stdout, "unknown") {
		t.Fatalf("missing diagnostic or fallback: %s / %s", stderr, stdout)
	}
	_, _, code = run(t, dir, "--unknown-flag")
	if code != 2 {
		t.Fatalf("unknown flag exit code = %d", code)
	}
	_, _, code = run(t, dir, "--date-as=bogus", ".")
	if code != 1 {
		t.Fatalf("invalid enum exit code = %d", code)
	}
	_, _, code = run(t, dir)
	if code != 2 {
		t.Fatalf("missing input exit code = %d", code)
	}
}
