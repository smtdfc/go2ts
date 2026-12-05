package ts

import (
	"sort"

	"github.com/smtdfc/go2ts/internal/model"
)

func Emit(files []model.File, opt Options) []byte {
	w := NewWriter()
	header(w)
	for _, file := range files {
		emitDecls(w, file, opt)
	}
	return []byte(w.String())
}

func EmitSplit(files []model.File, opt Options) map[string][]byte {
	known := map[string]string{}
	for _, file := range files {
		known[file.Path] = file.Package
	}
	result := map[string][]byte{}
	for _, file := range files {
		local := opt
		local.Split = true
		local.CurrentPackage = file.Package
		imports := collectImports(file, known)
		w := NewWriter()
		header(w)
		for _, line := range imports {
			w.Line(line)
		}
		if len(imports) > 0 {
			w.Blank()
		}
		emitDecls(w, file, local)
		result[file.Package+".ts"] = []byte(w.String())
	}
	result["index.ts"] = []byte(indexSource(files))
	return result
}

func indexSource(files []model.File) string {
	var w Writer
	header(&w)
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, file.Package)
	}
	sort.Strings(names)
	for _, name := range names {
		w.Line("export * from './" + name + "';")
	}
	return w.String()
}

func emitDecls(w *Writer, file model.File, opt Options) {
	for _, name := range file.Placeholders {
		w.Line(exportKeyword(opt) + "type " + TypeName(name) + " = unknown;")
	}
	if len(file.Placeholders) > 0 {
		w.Blank()
	}
	for i, decl := range file.Decls {
		if i > 0 || len(file.Placeholders) > 0 {
			if needsBlankBefore(decl) {
				w.Blank()
			}
		}
		emitDecl(w, decl, opt)
	}
}

func needsBlankBefore(decl model.Decl) bool {
	switch decl.(type) {
	case model.Const, model.DeclareConst:
		return false
	default:
		return true
	}
}

func emitDecl(w *Writer, decl model.Decl, opt Options) {
	switch v := decl.(type) {
	case model.Interface:
		if opt.EmbedStyle == model.EmbedIntersection {
			writeIntersectionAlias(w, v, opt)
		} else {
			writeInterface(w, v, opt)
		}
	case model.Alias:
		if isUnionType(v.Type) {
			writeUnion(w, v, opt)
		} else {
			writeAlias(w, v, opt)
		}
	case model.Enum:
		writeEnum(w, v, opt)
	case model.Const:
		writeConst(w, v, opt)
	case model.DeclareConst:
		writeDeclareConst(w, v, opt)
	}
}
