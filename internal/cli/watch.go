package cli

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/smtdfc/go2ts/internal/config"
)

func (r *Runner) watch(c *config.Config, patterns []string) int {
	previous := fingerprint(r.Dir)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	for {
		select {
		case <-ticker.C:
			current := fingerprint(r.Dir)
			if current != previous {
				previous = current
				r.writeOutputs(c, patterns)
			}
		case <-signals:
			return 0
		}
	}
}

func fingerprint(dir string) string {
	hash := sha256.New()
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == ".git" || entry.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".go") && entry.Name() != "go2ts.yaml" {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		fmt.Fprintf(hash, "%s:%d:%d\n", path, info.Size(), info.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}
