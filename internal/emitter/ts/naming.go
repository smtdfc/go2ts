package ts

import "strconv"

var reservedWords = map[string]bool{
	"break": true, "case": true, "catch": true, "class": true, "const": true,
	"continue": true, "debugger": true, "default": true, "delete": true, "do": true,
	"else": true, "enum": true, "export": true, "extends": true, "false": true,
	"finally": true, "for": true, "function": true, "if": true, "import": true,
	"in": true, "instanceof": true, "new": true, "null": true, "return": true,
	"super": true, "switch": true, "this": true, "throw": true, "true": true,
	"try": true, "typeof": true, "var": true, "void": true, "while": true,
	"with": true, "yield": true, "let": true, "static": true, "implements": true,
	"interface": true, "package": true, "private": true, "protected": true,
	"public": true, "await": true, "abstract": true, "as": true, "declare": true,
	"is": true, "keyof": true, "module": true, "namespace": true, "readonly": true,
	"require": true, "satisfies": true, "type": true,
}

func PropertyName(name string) string {
	if validIdentifier(name) && !reservedWords[name] {
		return name
	}
	return strconv.Quote(name)
}

func TypeName(name string) string {
	if validIdentifier(name) {
		return name
	}
	return strconv.Quote(name)
}

func validIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for i, ch := range name {
		if ch == '_' || ch == '$' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' {
			continue
		}
		if i > 0 && ch >= '0' && ch <= '9' {
			continue
		}
		return false
	}
	return true
}
