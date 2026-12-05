package loader

import "testing"

func TestMatchGlob(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"*.gen.go", "/a/b/model.gen.go", false},
		{"/a/b/*.go", "/a/b/model.go", true},
		{"/a/**/*.go", "/a/b/c/model.go", true},
		{"/a/**/skip.go", "/a/skip.go", true},
		{"/a/**/skip.go", "/b/skip.go", false},
		{"/a/*/skip.go", "/a/b/c/skip.go", false},
		{"[", "/a/[", false},
	}
	for _, tc := range cases {
		t.Run(tc.pattern+"~"+tc.path, func(t *testing.T) {
			t.Parallel()
			if got := matchGlob(tc.pattern, tc.path); got != tc.want {
				t.Fatalf("matchGlob(%q, %q) = %v", tc.pattern, tc.path, got)
			}
		})
	}
}

func TestExcluded(t *testing.T) {
	t.Parallel()
	if !excluded("/a/b/model.gen.go", []string{"*.gen.go"}) {
		t.Fatal("basename pattern did not match")
	}
	if excluded("/a/b/model.go", []string{"*.gen.go"}) {
		t.Fatal("unexpected match")
	}
}
