package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
)

func (c checker) lint(targets []string, staged map[string]bool) error {
	args := []string{
		"run", "--allow-parallel-runners",
		"--output.json.path=stdout", "--output.text.path=", "--show-stats=false",
		"--path-mode=abs", "--issues-exit-code=0", "--max-issues-per-linter=0", "--max-same-issues=0",
	}
	out, err := c.tool("golangci-lint", append(args, targets...)...)
	if err != nil {
		return err
	}

	var report struct {
		Issues []struct {
			FromLinter string
			Text       string
			Pos        token.Position
		}
	}
	if err := json.Unmarshal(out, &report); err != nil {
		return fmt.Errorf("read golangci-lint report: %w", err)
	}
	var failed bool
	for _, issue := range report.Issues {
		pos := issue.Pos
		path := pos.Filename
		if !filepath.IsAbs(path) {
			path = filepath.Join(c.dir, path)
		}
		if issue.FromLinter != "typecheck" && !staged[path] {
			continue
		}
		pos.Filename, err = filepath.Rel(c.snapshot, path)
		if err != nil {
			pos.Filename = path
		}
		fmt.Fprintf(os.Stderr, "%s: %s (%s)\n", pos, issue.Text, issue.FromLinter)
		failed = true
	}
	if failed {
		return errors.New("golangci-lint reported diagnostics in staged code")
	}
	return nil
}
