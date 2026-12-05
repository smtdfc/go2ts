package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

type stringList []string

func (s *stringList) String() string {
	return strings.Join(*s, ",")
}

func (s *stringList) Set(value string) error {
	*s = append(*s, value)
	return nil
}

type flags struct {
	config            string
	out               string
	split             bool
	exclude           stringList
	includeUnexported bool
	includeVars       bool
	dateAs            string
	int64As           string
	anyAs             string
	optionalStyle     string
	export            bool
	readonly          bool
	watch             bool
	tag               string
	enumStyle         string
	order             string
	embedStyle        string
	fieldCase         string
	methodOnly        string
	patterns          []string
	set               map[string]bool
}

func parseFlags(args []string, stderr io.Writer) (*flags, error) {
	f := &flags{set: map[string]bool{}}
	fs := flag.NewFlagSet("go2ts", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&f.config, "config", "", "path to go2ts.yaml")
	fs.StringVar(&f.out, "out", "", "output .ts file, or directory with --split")
	fs.BoolVar(&f.split, "split", false, "write one file per package")
	fs.Var(&f.exclude, "exclude", "exclude files matching glob (repeatable)")
	fs.BoolVar(&f.includeUnexported, "include-unexported", false, "include unexported declarations")
	fs.BoolVar(&f.includeVars, "include-vars", false, "include package-level vars")
	fs.StringVar(&f.dateAs, "date-as", "", "string|Date")
	fs.StringVar(&f.int64As, "int64-as", "", "number|string|bigint")
	fs.StringVar(&f.anyAs, "any-as", "", "unknown|any")
	fs.StringVar(&f.optionalStyle, "optional-style", "", "question|undefined|null")
	fs.BoolVar(&f.export, "export", true, "emit export keywords")
	fs.BoolVar(&f.readonly, "readonly", false, "mark all fields readonly")
	fs.BoolVar(&f.watch, "watch", false, "regenerate when inputs change")
	fs.StringVar(&f.tag, "tag", "", "struct tag to use instead of json")
	fs.StringVar(&f.enumStyle, "enum-style", "", "union|enum|const-object")
	fs.StringVar(&f.order, "order", "", "source|alphabetical")
	fs.StringVar(&f.embedStyle, "embed-style", "", "flatten|extends|intersection")
	fs.StringVar(&f.fieldCase, "field-case", "", "original|lower|camel|pascal|snake")
	fs.StringVar(&f.methodOnly, "method-only", "", "skip|unknown")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: go2ts [flags] <file|dir|package pattern> ...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	fs.Visit(func(flag *flag.Flag) { f.set[flag.Name] = true })
	f.patterns = fs.Args()
	return f, nil
}

func (f *flags) changed(name string) bool {
	return f.set[name]
}
