package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyOK(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	hooks := filepath.Join(dir, "hooks.json")
	content := `{
  "hooks": {
    "SessionStart": [
      {"matcher": "^resume$", "hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]},
      {"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}
    ],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-title --workspace-only"}]}],
    "Stop": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}],
    "SessionEnd": [{"hooks": [{"command": "/tmp/agmsg"}]}]
  }
}
`
	if err := os.WriteFile(hooks, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	homeDir := filepath.Join(dir, "userhome")
	binDir := filepath.Join(homeDir, ".config", "claude", "hooks")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(binDir, "herdr-task-label")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(bin), "herdr-title"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if rc := run(&buf, hooks, homeDir); rc != exitOK {
		t.Fatalf("rc=%d out=%s", rc, buf.String())
	}
}

func TestVerifyRejectsResumeOnlySessionStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	hooks := filepath.Join(dir, "hooks.json")
	content := `{
  "hooks": {
    "SessionStart": [{"matcher": "^resume$", "hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-title --workspace-only"}]}],
    "Stop": [{"matcher": "", "hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}]
  }
}
`
	if err := os.WriteFile(hooks, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	homeDir := filepath.Join(dir, "userhome")
	bin := filepath.Join(homeDir, ".config", "claude", "hooks", "herdr-task-label")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(bin), "herdr-title"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if rc := run(&buf, hooks, homeDir); rc != exitPolicy {
		t.Fatalf("rc=%d out=%s", rc, buf.String())
	}
}

func TestVerifyRejectsSessionEndHerdr(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	hooks := filepath.Join(dir, "hooks.json")
	content := `{
  "hooks": {
    "SessionStart": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-title --workspace-only"}]}],
    "Stop": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}],
    "SessionEnd": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}]
  }
}
`
	if err := os.WriteFile(hooks, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	homeDir := filepath.Join(dir, "userhome")
	bin := filepath.Join(homeDir, ".config", "claude", "hooks", "herdr-task-label")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(bin), "herdr-title"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if rc := run(&buf, hooks, homeDir); rc != exitPolicy {
		t.Fatalf("rc=%d out=%s", rc, buf.String())
	}
}
