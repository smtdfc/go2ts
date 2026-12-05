package golden

import (
	"bytes"
	"flag"
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/smtdfc/go2ts/internal/cli"
)

var update = flag.Bool("update", false, "regenerate golden files")

func findRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			t.Fatal("could not find go2ts root")
		}
		wd = parent
	}
	_ = build.Default
	_ = runtime.GOROOT()
	return wd
}

func TestGoldens(t *testing.T) {
	t.Parallel()
	root := findRoot(t)
	testdataDir := filepath.Join(root, "testdata")
	entries, err := os.ReadDir(testdataDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			name := entry.Name()
			fixtureDir := filepath.Join(testdataDir, name)
			flags := []string{"--out=-", "."}
			if flagsFile, err := os.ReadFile(filepath.Join(fixtureDir, "flags.txt")); err == nil {
				if extra := strings.Fields(string(flagsFile)); len(extra) > 0 {
					flags = append(extra, ".")
				}
			}
			if configPath := filepath.Join(testdataDir, name+".yaml"); configPath != "" {
				if _, err := os.Stat(configPath); err == nil {
					flags = append(flags, "--config", configPath)
				}
			}
			var stdout, stderr bytes.Buffer
			code := (&cli.Runner{Dir: fixtureDir, Stdout: &stdout, Stderr: &stderr}).Run(flags)
			if code != 0 {
				t.Fatalf("go2ts exited with %d:\n%s", code, stderr.String())
			}
			goldenPath := filepath.Join(fixtureDir, "output.ts.golden")
			got := stdout.String()
			want := got
			if !*update {
				content, err := os.ReadFile(goldenPath)
				if err != nil {
					t.Fatalf("no golden file: %v\nactual:\n%s", err, got)
				}
				want = string(content)
			}
			if got != want || *update {
				if *update {
					if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
						t.Fatal(err)
					}
					t.Logf("regenerated golden")
				} else {
					t.Errorf("output mismatch\n--- want ---\n%s\n--- got ---\n%s", want, got)
				}
			}
		})
	}
}
