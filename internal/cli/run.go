package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/smtdfc/go2ts/internal/config"
	"github.com/smtdfc/go2ts/internal/diag"
)

type Runner struct {
	Dir    string
	Stdout io.Writer
	Stderr io.Writer
}

func Run(args []string, stdout, stderr io.Writer) int {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return (&Runner{Dir: dir, Stdout: stdout, Stderr: stderr}).Run(args)
}

func (r *Runner) Run(args []string) int {
	f, err := parseFlags(args, r.Stderr)
	if err == flag.ErrHelp {
		return 0
	}
	if err != nil {
		return 2
	}
	configPath := f.config
	if configPath != "" && !filepath.IsAbs(configPath) {
		configPath = filepath.Join(r.Dir, configPath)
	}
	if configPath == "" {
		local := filepath.Join(r.Dir, "go2ts.yaml")
		if _, err := os.Stat(local); err == nil {
			configPath = local
		}
	}
	c, err := loadConfig(configPath)
	if err != nil {
		fmt.Fprintf(r.Stderr, "go2ts: %v\n", err)
		return 1
	}
	f.apply(c)
	if err := c.Validate(); err != nil {
		fmt.Fprintf(r.Stderr, "go2ts: %v\n", err)
		return 1
	}
	if len(f.patterns) == 0 {
		fmt.Fprintln(r.Stderr, "go2ts: no input files or patterns")
		return 2
	}
	code := r.writeOutputs(c, f.patterns)
	if c.Watch && code == 0 {
		return r.watch(c, f.patterns)
	}
	return code
}

func (r *Runner) writeOutputs(c *config.Config, patterns []string) int {
	result, diagnostics, err := convert(r.Dir, c, patterns)
	for _, item := range diagnostics {
		fmt.Fprintln(r.Stderr, item.String())
	}
	if err != nil {
		fmt.Fprintf(r.Stderr, "go2ts: %v\n", err)
		return 1
	}
	if err := r.write(result, c); err != nil {
		fmt.Fprintf(r.Stderr, "go2ts: %v\n", err)
		return 1
	}
	for _, item := range diagnostics {
		if item.Severity == diag.Error {
			return 1
		}
	}
	return 0
}

func (r *Runner) write(result *outputs, c *config.Config) error {
	if c.Split {
		if c.Out == "" || c.Out == "-" {
			return fmt.Errorf("--split requires --out <directory>")
		}
		dir := r.resolve(c.Out)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		names := make([]string, 0, len(result.split))
		for name := range result.split {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if err := os.WriteFile(filepath.Join(dir, name), result.split[name], 0o644); err != nil {
				return err
			}
		}
		return nil
	}
	out := c.Out
	if out == "" || out == "-" {
		_, err := r.Stdout.Write(result.single)
		return err
	}
	return os.WriteFile(r.resolve(out), result.single, 0o644)
}

func (r *Runner) resolve(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(r.Dir, path)
}
