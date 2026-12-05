package mapper_test

import (
	"testing"

	"github.com/smtdfc/go2ts/internal/diag"
	"github.com/smtdfc/go2ts/internal/mapper"
)

func FuzzMapSource(f *testing.F) {
	seeds := []string{
		`package p
type T struct {
	A int
	B []string
	C map[string]int
	D *T
	E interface{}
}
type N int
const (
	_ N = iota
	X
	Y
)
`,
		`package p
type G[T any] struct { V T }
type U interface { ~int | ~float64 }
type S string
const A S = "a"
var B = []int{1, 2}
`,
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		opt := mapper.DefaultOptions()
		diagCollector := &diag.Collector{}
		_ = mapper.Options{}
		_ = opt
		_ = diagCollector
		if err := mapper.CheckSource(src); err != nil {
			_ = err
		}
	})
}
