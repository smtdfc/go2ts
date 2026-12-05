package loader

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"

	"github.com/smtdfc/go2ts/internal/diag"
)

type Package struct {
	Name       string
	ImportPath string
	Dir        string
	Fset       *token.FileSet
	Syntax     []*ast.File
	Types      *types.Package
	Info       *types.Info
}

type Options struct {
	Dir     string
	Exclude []string
	Diag    *diag.Collector
}

type Loader struct {
	Dir     string
	Exclude []string
	Diag    *diag.Collector
}

func (o Options) Load(patterns []string) ([]*Package, error) {
	loader := &Loader{Dir: o.Dir, Exclude: o.Exclude, Diag: o.Diag}
	return loader.Load(patterns)
}
func (l *Loader) Load(patterns []string) ([]*Package, error) {
	if len(patterns) == 0 {
		return nil, fmt.Errorf("no input files or patterns")
	}
	if l.Dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		l.Dir = wd
	}
	resolvedPatterns := make([]string, len(patterns))
	for i, pattern := range patterns {
		if filepath.IsAbs(pattern) && l.Dir != "" {
			resolved, err := filepath.Rel(l.Dir, pattern)
			if err != nil {
				resolved = pattern
			}
			resolvedPatterns[i] = resolved
		} else {
			resolvedPatterns[i] = pattern
		}
	}
	listed, err := listPackages(l.Dir, resolvedPatterns)
	if err != nil {
		return nil, err
	}
	if len(listed) == 0 {
		return nil, fmt.Errorf("no packages matched %v in %s", patterns, l.Dir)
	}
	index := make(map[string]listPackage, len(listed))
	for _, pkg := range listed {
		index[pkg.ImportPath] = pkg
	}

	fset := token.NewFileSet()
	parsed := make(map[string][]*ast.File)
	parse := func(pkg listPackage) []*ast.File { return l.parseFiles(fset, pkg) }
	checker := newSourceImporter(fset, index, parsed, l.Diag, parse)

	var targets []listPackage
	for _, pkg := range listed {
		if pkg.DepOnly {
			continue
		}
		if len(l.Exclude) > 0 && excludedDir(pkg.Dir, l.Exclude) {
			continue
		}
		files := parse(pkg)
		if len(files) == 0 {
			continue
		}
		parsed[pkg.ImportPath] = files
		targets = append(targets, pkg)
	}

	var result []*Package
	for _, target := range targets {
		info := newInfo()
		conf := types.Config{
			Importer:         checker,
			IgnoreFuncBodies: true,
			FakeImportC:      true,
			Error: func(err error) {
				checker.report(target.ImportPath, err)
			},
		}
		pkg, err := conf.Check(target.ImportPath, fset, parsed[target.ImportPath], info)
		if err != nil && pkg == nil {
			pkg = types.NewPackage(target.ImportPath, target.Name)
			pkg.MarkComplete()
		}
		checker.cache[target.ImportPath] = pkg
		result = append(result, &Package{
			Name:       target.Name,
			ImportPath: target.ImportPath,
			Dir:        target.Dir,
			Fset:       fset,
			Syntax:     parsed[target.ImportPath],
			Types:      pkg,
			Info:       info,
		})
	}
	sort.Slice(result, func(a, b int) bool { return result[a].ImportPath < result[b].ImportPath })
	return result, nil
}

func (l *Loader) parseFiles(fset *token.FileSet, pkg listPackage) []*ast.File {
	var files []*ast.File
	for _, name := range pkg.sourceFiles() {
		path := filepath.Join(pkg.Dir, name)
		if excluded(path, l.Exclude) {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			l.Diag.Warn(token.Position{Filename: path}, "read file: %v", err)
			continue
		}
		file, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.AllErrors)
		if err != nil {
			l.Diag.Warn(token.Position{Filename: path}, "parse file: %v", err)
		}
		if file != nil {
			files = append(files, file)
		}
	}
	sort.Slice(files, func(a, b int) bool {
		return files[a].Name.NamePos < files[b].Name.NamePos
	})
	return files
}
