package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func audit() {
	home, err := os.UserHomeDir()
	check(err)
	state := filepath.Join(home, ".local/state/agent-audit")
	check(os.MkdirAll(state, 0700))
	out, err := os.CreateTemp(state, time.Now().Format("2006-01-02-150405-")+"*.txt")
	check(err)
	fmt.Println(out.Name())
	failures := 0
	record := func(label string, ok bool) {
		if !ok {
			failures++
		}
		_, err := fmt.Fprintf(out, "%s ok=%t\n", label, ok)
		check(err)
	}
	check(os.Chdir(filepath.Join(home, ".config")))
	for _, pair := range [][2]string{
		{"agents/AGENTS.md", "claude/AGENTS.md"},
		{"agents/AGENTS.md", "codex/claude-rules.md"},
		{"CLAUDE.md", "AGENTS.md"},
	} {
		a, e := os.Stat(pair[0])
		b, f := os.Stat(pair[1])
		record(pair[1], e == nil && f == nil && os.SameFile(a, b))
	}
	for file, marker := range map[string]string{"claude/CLAUDE.md": "\n@AGENTS.md\n", ".cursor/rules/personal-agent.mdc": "~/.config/agents/AGENTS.md", "codex/AGENTS.md": "claude-rules.md"} {
		b, e := os.ReadFile(file)
		record(file, e == nil && strings.Contains(string(b), marker))
	}
	self, err := os.Executable()
	check(err)
	var targets map[string]string
	data, e := os.ReadFile("agent-evals/targets.json")
	record("targets", e == nil && json.Unmarshal(data, &targets) == nil && len(targets) > 0)
	cases, e := os.ReadFile("agent-evals/cases.md")
	prompts, err := filepath.Glob("agent-evals/prompts/*.txt")
	check(err)
	record("inventory", e == nil && len(prompts) == len(targets) && strings.Count(string(cases), "\n## ") == len(targets))
	for id := range targets {
		if !regexp.MustCompile("^[a-z0-9][a-z0-9-]*$").MatchString(id) {
			record("invalid case", false)
			continue
		}
		record(id, strings.Count(string(cases), "\n## "+id+"\n") == 1 && strings.Contains(string(cases), "(prompts/"+id+".txt)"))
		for _, agent := range []string{"claude", "codex", "cursor"} {
			record(id+" "+agent, exec.Command(self, "-validate", "-case", id, "-agent", agent).Run() == nil)
		}
	}
	projects, err := os.ReadDir("claude/projects")
	record("projects", err == nil)
	blocked := regexp.MustCompile(`(?i)private|secrets|credential|token|^\.env|^id_(rsa|ed25519)`)
	checked, skipped := 0, 0
	for _, p := range projects {
		if !p.IsDir() {
			continue
		}
		if blocked.MatchString(p.Name()) {
			skipped++
			continue
		}
		dir := filepath.Join(home, ".config/claude/projects", p.Name(), "memory")
		info, e := os.Lstat(dir)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil || !info.IsDir() {
			skipped++
			continue
		}
		safe := true
		for _, name := range []string{"MEMORY.md", "ARCHIVED"} {
			info, err := os.Lstat(filepath.Join(dir, name))
			if os.IsNotExist(err) && name == "ARCHIVED" {
				continue
			}
			if err != nil || !info.Mode().IsRegular() {
				safe = false
			}
		}
		if !safe {
			record(p.Name(), false)
			continue
		}
		checked++
		record(p.Name(), exec.Command(filepath.Join(home, ".local/bin/agent-audit-index"), "index", dir).Run() == nil)
	}
	record("memory coverage", checked > 0)
	_, err = fmt.Fprintf(out, "cases=%d agents=3 memories=%d skipped=%d failures=%d\n", len(targets), checked, skipped, failures)
	check(err)
	check(out.Close())
	if failures > 0 {
		os.Exit(1)
	}
}
