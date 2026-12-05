package diag

import (
	"fmt"
	"go/token"
	"sort"
)

type Severity string

const (
	Warning Severity = "warning"
	Error   Severity = "error"
)

type Diagnostic struct {
	Pos      token.Position
	Severity Severity
	Message  string
}

func (d Diagnostic) String() string {
	prefix := ""
	if d.Pos.IsValid() {
		prefix = d.Pos.String() + ": "
	}
	return prefix + string(d.Severity) + ": " + d.Message
}

type Collector struct {
	items []Diagnostic
}

func (c *Collector) Warn(pos token.Position, format string, args ...any) {
	c.add(pos, Warning, format, args...)
}

func (c *Collector) Errorf(pos token.Position, format string, args ...any) {
	c.add(pos, Error, format, args...)
}

func (c *Collector) add(pos token.Position, severity Severity, format string, args ...any) {
	c.items = append(c.items, Diagnostic{Pos: pos, Severity: severity, Message: fmt.Sprintf(format, args...)})
}

func (c *Collector) All() []Diagnostic {
	result := append([]Diagnostic(nil), c.items...)
	sort.SliceStable(result, func(i, j int) bool {
		a, b := result[i], result[j]
		if a.Pos.Filename != b.Pos.Filename {
			return a.Pos.Filename < b.Pos.Filename
		}
		if a.Pos.Offset != b.Pos.Offset {
			return a.Pos.Offset < b.Pos.Offset
		}
		if a.Severity != b.Severity {
			return a.Severity < b.Severity
		}
		return a.Message < b.Message
	})
	return result
}

func (c *Collector) Warnings() []Diagnostic {
	return filter(c.All(), Warning)
}

func (c *Collector) Errors() []Diagnostic {
	return filter(c.All(), Error)
}

func (c *Collector) HasErrors() bool {
	return len(c.Errors()) > 0
}

func filter(items []Diagnostic, severity Severity) []Diagnostic {
	var result []Diagnostic
	for _, item := range items {
		if item.Severity == severity {
			result = append(result, item)
		}
	}
	return result
}
