package loader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
)

type listPackage struct {
	Dir        string
	ImportPath string
	Name       string
	GoFiles    []string
	CgoFiles   []string
	Goroot     bool
	DepOnly    bool
	Error      *struct {
		Err string
	}
}

func listPackages(dir string, patterns []string) ([]listPackage, error) {
	args := append([]string{"list", "-json", "-e", "-deps"}, patterns...)
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := stderr.String()
		if detail == "" {
			detail = err.Error()
		}
		return nil, fmt.Errorf("go list: %s", detail)
	}

	var packages []listPackage
	decoder := json.NewDecoder(bytes.NewReader(stdout.Bytes()))
	for decoder.More() {
		var pkg listPackage
		if err := decoder.Decode(&pkg); err != nil {
			return nil, fmt.Errorf("decode go list output: %w", err)
		}
		packages = append(packages, pkg)
	}
	return packages, nil
}

func (p listPackage) sourceFiles() []string {
	files := append([]string(nil), p.GoFiles...)
	return append(files, p.CgoFiles...)
}
