package ts

import (
	"fmt"
	"sort"
	"strings"

	"github.com/smtdfc/go2ts/internal/model"
)

func collectImports(file model.File, known map[string]string) []string {
	seen := map[string]bool{}
	for _, decl := range file.Decls {
		for _, named := range declNamedTypes(decl) {
			if named.ImportPath == "" || named.Pkg == file.Package {
				continue
			}
			if name, ok := known[named.ImportPath]; ok {
				seen[fmt.Sprintf("import type { %s } from './%s';", TypeName(named.Name), name)] = true
			}
		}
	}
	var result []string
	for line := range seen {
		result = append(result, line)
	}
	sort.Strings(result)
	return result
}

func declNamedTypes(decl model.Decl) []model.Named {
	var result []model.Named
	add := func(t model.Type) {
		walkType(t, func(named model.Named) { result = append(result, named) })
	}
	switch v := decl.(type) {
	case model.Interface:
		for _, field := range v.Fields {
			add(field.Type)
		}
		for _, parent := range v.Extends {
			add(parent)
		}
	case model.Alias:
		add(v.Type)
	case model.DeclareConst:
		add(v.Type)
	}
	return result
}

func walkType(t model.Type, visit func(model.Named)) {
	switch v := t.(type) {
	case model.Named:
		visit(v)
		for _, arg := range v.Args {
			walkType(arg, visit)
		}
	case model.Nullable:
		walkType(v.Elem, visit)
	case model.Array:
		walkType(v.Elem, visit)
	case model.Record:
		walkType(v.Key, visit)
		walkType(v.Value, visit)
	case model.Object:
		for _, field := range v.Fields {
			walkType(field.Type, visit)
		}
	case model.Union:
		for _, member := range v.Members {
			walkType(member, visit)
		}
	case model.Intersection:
		for _, member := range v.Members {
			walkType(member, visit)
		}
	}
}

func moduleName(path string) string {
	name := path[strings.LastIndex(path, "/")+1:]
	if name == "" {
		return "index"
	}
	return name
}
