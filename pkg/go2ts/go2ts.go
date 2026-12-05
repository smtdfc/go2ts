// Package go2ts converts Go source to TypeScript declarations.
package go2ts

import (
	"io"
	"os"
	"path/filepath"

	"github.com/smtdfc/go2ts/internal/config"
	"github.com/smtdfc/go2ts/internal/diag"
	"github.com/smtdfc/go2ts/internal/emitter/ts"
	"github.com/smtdfc/go2ts/internal/loader"
	"github.com/smtdfc/go2ts/internal/mapper"
	"github.com/smtdfc/go2ts/internal/model"
)

type Options = config.Config

type Result struct {
	Single      []byte
	Split       map[string][]byte
	Diagnostics []diag.Diagnostic
}

func Convert(patterns []string, opt Options) (*Result, error) {
	return convert(patterns, opt, false)
}

func ConvertDir(dir string, opt Options) (*Result, error) {
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		dir = wd
	}
	opt.Dir = dir
	return convert([]string{"."}, opt, false)
}

func ConvertSource(src string, opt Options) (*Result, error) {
	dir := os.TempDir()
	// Create a temporary module containing the source.
	tmpDir, err := os.MkdirTemp(dir, "go2ts-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module example.com/go2ts-temp\n\ngo 1.24\n"), 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte(src), 0o644); err != nil {
		return nil, err
	}
	return ConvertDir(tmpDir, opt)
}

func convert(patterns []string, opt config.Config, useDir bool) (*Result, error) {
	collector := &diag.Collector{}
	loaderOptions := loader.Options{
		Dir:     opt.Dir,
		Exclude: opt.Exclude,
		Diag:    collector,
	}
	pkgs, err := loaderOptions.Load(patterns)
	if err != nil {
		return nil, err
	}
	mapped := mapper.Map(pkgs, mapperOptions(opt), collector)
	result := &Result{Diagnostics: collector.All()}
	if opt.Split {
		result.Split = ts.EmitSplit(mapped, tsOptions(opt))
	} else {
		result.Single = ts.Emit(mapped, tsOptions(opt))
	}
	_ = useDir
	return result, nil
}

func mapperOptions(c config.Config) mapper.Options {
	opt := mapper.DefaultOptions()
	opt.Tag = c.Tag
	opt.IncludeUnexported = c.IncludeUnexported
	opt.IncludeVars = c.IncludeVars
	opt.Readonly = c.Readonly
	opt.Order = model.Order(c.Order)
	opt.EmbedStyle = model.EmbedStyle(c.EmbedStyle)
	opt.FieldCase = model.FieldCase(c.FieldCase)
	opt.MethodOnly = model.MethodOnly(c.MethodOnly)
	opt.TypeMappings = c.TypeMappings
	opt.DateAs = model.DateStyle(c.DateAs)
	opt.Int64As = model.Int64Style(c.Int64As)
	if c.AnyAs == "any" {
		opt.AnyAs = model.AnyAny
	} else {
		opt.AnyAs = model.AnyUnknown
	}
	style, ok := model.ParseEnumStyle(c.EnumStyle)
	if ok {
		opt.EnumStyle = style
	}
	return opt
}

func tsOptions(c config.Config) ts.Options {
	export := c.ExportEnabled()
	return ts.Options{
		Export:        export,
		OptionalStyle: model.OptionalStyle(c.OptionalStyle),
		EmbedStyle:    model.EmbedStyle(c.EmbedStyle),
	}
}

func (r *Result) WriteTo(writer io.Writer, filename string) error {
	if len(r.Single) > 0 {
		_, err := writer.Write(r.Single)
		return err
	}
	if r.Split != nil {
		for name, content := range r.Split {
			if filename != "" && name == "index.ts" {
				continue
			}
			_, err := writer.Write(content)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
