package diag_test

import (
	"go/token"
	"strings"
	"testing"

	"github.com/smtdfc/go2ts/internal/diag"
)

func TestCollectorSortingAndFormatting(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()
	f := fset.AddFile("b.go", -1, 100)
	c := &diag.Collector{}
	c.Warn(token.Position{Filename: "b.go", Line: 2, Column: 1, Offset: 10}, "later %d", 2)
	c.Errorf(token.Position{Filename: "a.go", Line: 1, Column: 3, Offset: 3}, "first")
	c.Warn(token.Position{Filename: "b.go", Line: 1, Column: 1, Offset: 1}, "earlier")

	got := c.All()
	if len(got) != 3 {
		t.Fatalf("got %d diagnostics, want 3", len(got))
	}
	if got[0].Message != "first" || got[1].Message != "earlier" || got[2].Message != "later 2" {
		t.Fatalf("unexpected order: %v", got)
	}
	if !c.HasErrors() || len(c.Warnings()) != 2 || len(c.Errors()) != 1 {
		t.Fatalf("unexpected counts: errors=%v warnings=%v", c.Errors(), c.Warnings())
	}
	if s := got[0].String(); !strings.HasPrefix(s, "a.go:1:3: error: first") {
		t.Fatalf("String() = %q", s)
	}
	_ = f
}

func TestEmptyCollector(t *testing.T) {
	t.Parallel()

	c := &diag.Collector{}
	if c.HasErrors() || len(c.All()) != 0 {
		t.Fatal("empty collector returned diagnostics")
	}
	if s := (diag.Diagnostic{Severity: diag.Warning, Message: "x"}).String(); s != "warning: x" {
		t.Fatalf("String() = %q", s)
	}
}
