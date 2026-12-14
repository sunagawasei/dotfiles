// Command go-precommit checks staged Go files using gopls and golangci-lint.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "go-precommit:", err)
		os.Exit(1)
	}
}

func run() error {
	diff, err := git("diff", "--cached", "--name-only", "--no-renames", "--no-relative", "--diff-filter=ACMT", "-z", "--", "*.go")
	if err != nil || len(diff) == 0 {
		return err
	}

	index, err := readIndex()
	if err != nil {
		return err
	}
	modules := make(map[string][]string)
	for file := range strings.SplitSeq(string(diff), "\x00") {
		if _, exists := index[file]; !exists {
			continue
		}
		if manifest := nearestManifest(index, filepath.Dir(file), "go.mod"); manifest != "" {
			module := filepath.Dir(manifest)
			modules[module] = append(modules[module], file)
		}
	}
	if len(modules) == 0 {
		return nil
	}

	root, err := os.MkdirTemp("", "go-precommit-")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.RemoveAll(root); err != nil {
			fmt.Fprintln(os.Stderr, "go-precommit:", err)
		}
	}()
	absoluteRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	snapshot := filepath.Join(absoluteRoot, "index")
	if err := writeSnapshot(snapshot, index); err != nil {
		return err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	env, err := analysisEnv(filepath.Join(root, "gopls"))
	if err != nil {
		return err
	}
	tools := filepath.Join(home, ".local", "bin")
	var result error
	for _, module := range sortedKeys(modules) {
		workspace := "off"
		if manifest := nearestManifest(index, module, "go.work"); manifest != "" && os.Getenv("GOWORK") != "off" {
			workspace = filepath.Join(snapshot, manifest)
		}
		check := checker{
			snapshot: snapshot,
			dir:      filepath.Join(snapshot, module),
			tools:    tools,
			env:      append(env, "GOWORK="+workspace),
		}
		result = errors.Join(result, check.module(modules[module]))
	}
	return result
}

func nearestManifest(index map[string]string, dir, name string) string {
	for {
		path := filepath.Join(dir, name)
		if _, exists := index[path]; exists {
			return path
		}
		if dir == "." {
			return ""
		}
		dir = filepath.Dir(dir)
	}
}

func git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}

func analysisEnv(cache string) ([]string, error) {
	local, err := git("rev-parse", "--local-env-vars")
	if err != nil {
		return nil, err
	}
	gitVars := strings.Fields(string(local))
	env := slices.DeleteFunc(os.Environ(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return key == "GOWORK" || slices.Contains(gitVars, key)
	})
	if os.Getenv("GOPLSCACHE") == "" {
		env = append(env, "GOPLSCACHE="+cache)
	}
	return env, nil
}

type checker struct {
	snapshot string
	dir      string
	tools    string
	env      []string
}

func (c checker) module(files []string) error {
	staged := make(map[string]bool, len(files))
	packages := make(map[string]bool)
	var goplsArgs, standalone []string
	for _, file := range files {
		path := filepath.Join(c.snapshot, file)
		staged[path] = true
		goplsArgs = append(goplsArgs, path)

		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if isStandalone(source) {
			standalone = append(standalone, path)
			continue
		}
		dir, err := filepath.Rel(c.dir, filepath.Dir(path))
		if err != nil {
			return err
		}
		if dir != "." {
			dir = "./" + dir
		}
		packages[dir] = true
	}

	result := c.gopls(goplsArgs)
	if len(packages) != 0 {
		result = errors.Join(result, c.lint(sortedKeys(packages), staged))
	}
	for _, file := range standalone {
		result = errors.Join(result, c.lint([]string{file}, staged))
	}
	return result
}

func isStandalone(source []byte) bool {
	for line := range bytes.SplitSeq(source, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if bytes.Equal(line, []byte("//go:build ignore")) {
			return true
		}
		if bytes.HasPrefix(line, []byte("package ")) {
			break
		}
	}
	return false
}

func (c checker) tool(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(filepath.Join(c.tools, name), args...)
	cmd.Dir, cmd.Env = c.dir, c.env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if stderr.Len() != 0 {
		fmt.Fprint(os.Stderr, strings.ReplaceAll(stderr.String(), c.snapshot+string(filepath.Separator), ""))
	}
	if err != nil {
		return out, fmt.Errorf("%s failed: %w", name, err)
	}
	return out, nil
}

func (c checker) gopls(files []string) error {
	out, err := c.tool("gopls", append([]string{"check", "-severity=hint"}, files...)...)
	if len(bytes.TrimSpace(out)) != 0 {
		fmt.Fprint(os.Stderr, strings.ReplaceAll(string(out), c.snapshot+string(filepath.Separator), ""))
		if err == nil {
			err = errors.New("gopls reported diagnostics in staged files")
		}
	}
	return err
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
