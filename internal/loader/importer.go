package loader

import (
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"
	"path/filepath"

	"github.com/smtdfc/go2ts/internal/diag"
)

type sourceImporter struct {
	fset     *token.FileSet
	index    map[string]listPackage
	parsed   map[string][]*ast.File
	cache    map[string]*types.Package
	checking map[string]bool
	fallback types.Importer
	diag     *diag.Collector
	info     *types.Info
	parse    func(listPackage) []*ast.File
}

func newSourceImporter(fset *token.FileSet, index map[string]listPackage, parsed map[string][]*ast.File, d *diag.Collector, parse func(listPackage) []*ast.File) *sourceImporter {
	return &sourceImporter{
		fset:     fset,
		index:    index,
		parsed:   parsed,
		parse:    parse,
		cache:    map[string]*types.Package{"unsafe": types.Unsafe},
		checking: map[string]bool{},
		fallback: importer.ForCompiler(fset, "gc", nil),
		diag:     d,
		info:     newInfo(),
	}
}

func newInfo() *types.Info {
	return &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Scopes:     map[ast.Node]*types.Scope{},
	}
}

func (i *sourceImporter) Import(path string) (*types.Package, error) {
	if pkg, ok := i.cache[path]; ok {
		return pkg, nil
	}
	if i.checking[path] {
		placeholder := types.NewPackage(path, path)
		placeholder.MarkComplete()
		return placeholder, nil
	}

	listed, ok := i.index[path]
	if !ok || listed.Goroot {
		return i.importFallback(path)
	}

	i.checking[path] = true
	defer delete(i.checking, path)

	files := i.parsed[path]
	if len(files) == 0 {
		files = i.parse(listed)
		i.parsed[path] = files
	}
	conf := types.Config{
		Importer:         i,
		IgnoreFuncBodies: true,
		FakeImportC:      true,
		Error:            func(err error) { i.report(path, err) },
	}
	pkg, err := conf.Check(path, i.fset, files, i.info)
	if err != nil && pkg == nil {
		return i.importFallback(path)
	}
	pkg.MarkComplete()
	i.cache[path] = pkg
	return pkg, nil
}

func (i *sourceImporter) importFallback(path string) (*types.Package, error) {
	pkg, err := i.fallback.Import(path)
	if err == nil {
		i.cache[path] = pkg
		return pkg, nil
	}
	name := filepath.Base(path)
	pkg = types.NewPackage(path, name)
	pkg.MarkComplete()
	i.cache[path] = pkg
	i.diag.Warn(token.Position{}, "cannot resolve imported package %s: type information unavailable", path)
	return pkg, nil
}

func (i *sourceImporter) report(path string, err error) {
	if typeErr, ok := err.(types.Error); ok {
		i.diag.Warn(i.fset.Position(typeErr.Pos), "%s", typeErr.Msg)
		return
	}
	i.diag.Warn(token.Position{}, "%s: %v", path, err)
}
