package loader

import (
	"path/filepath"
	"strings"
)

func matchGlob(pattern, path string) bool {
	pattern = filepath.ToSlash(pattern)
	path = filepath.ToSlash(path)
	if strings.Contains(pattern, "**") {
		return matchSegments(strings.Split(pattern, "/"), strings.Split(path, "/"))
	}
	matched, err := filepath.Match(pattern, path)
	return err == nil && matched
}

func matchSegments(pattern, path []string) bool {
	if len(pattern) == 0 {
		return len(path) == 0
	}
	if pattern[0] == "**" {
		for i := 0; i <= len(path); i++ {
			if matchSegments(pattern[1:], path[i:]) {
				return true
			}
		}
		return false
	}
	if len(path) == 0 {
		return false
	}
	matched, err := filepath.Match(pattern[0], path[0])
	if err != nil || !matched {
		return false
	}
	return matchSegments(pattern[1:], path[1:])
}

func excluded(path string, patterns []string) bool {
	for _, pattern := range patterns {
		if matchGlob(pattern, path) {
			return true
		}
		if !filepath.IsAbs(pattern) && matchGlob(pattern, filepath.Base(path)) {
			return true
		}
	}
	return false
}

func excludedDir(dir string, patterns []string) bool {
	for _, p := range patterns {
		if matchGlob(p, dir) {
			return true
		}
	}
	return false
}
