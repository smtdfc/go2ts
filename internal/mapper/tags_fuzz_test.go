package mapper

import (
	"testing"
)

func FuzzParseTSTag(f *testing.F) {
	seed := []string{
		"optional,readonly",
		"type=Record<string, number>",
		`type=Array<string | number>,required`,
		"-",
		"",
		"optional, readonly, type=X",
	}
	for _, s := range seed {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		result := parseTSTag(input)
		_ = result
	})
}

func TestParseTSTagNesting(t *testing.T) {
	t.Parallel()
	result := parseTSTag(`type=Record<string, number>,optional,required`)
	if result.Type != "Record<string, number>" || !result.SetOptional {
		t.Fatalf("result = %+v", result)
	}
	result = parseTSTag(`type=Array<string | number>`)
	if result.Type != "Array<string | number>" {
		t.Fatalf("result = %+v", result)
	}
	result = parseTSTag("name=renamed,skip")
	if result.Name != "renamed" || !result.Skip {
		t.Fatalf("result = %+v", result)
	}
}
