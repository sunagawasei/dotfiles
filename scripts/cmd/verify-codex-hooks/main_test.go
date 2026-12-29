package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func createHookBins(t *testing.T, homeDir string) {
	t.Helper()
	paths := []string{
		filepath.Join(homeDir, ".config", "claude", "hooks", "herdr-task-label"),
		filepath.Join(homeDir, ".config", "claude", "hooks", "herdr-title"),
		filepath.Join(homeDir, ".config", "claude", "hooks", "task-board-start"),
		filepath.Join(homeDir, ".config", "codex", "bin", "nvim-context"),
	}
	for _, p := range paths {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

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
    "UserPromptSubmit": [
      {"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-title --workspace-only"}]},
      {"hooks": [{"type": "command", "command": "~/.config/codex/bin/nvim-context"}]},
      {"matcher": "", "hooks": [{"type": "command", "command": "~/.config/claude/hooks/task-board-start"}]}
    ],
    "Stop": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}],
    "SessionEnd": [{"hooks": [{"command": "/tmp/agmsg"}]}]
  }
}
`
	if err := os.WriteFile(hooks, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	homeDir := filepath.Join(dir, "userhome")
	createHookBins(t, homeDir)
	var buf bytes.Buffer
	if rc := run(&buf, hooks, homeDir); rc != exitOK {
		t.Fatalf("rc=%d out=%s", rc, buf.String())
	}
}

func TestVerifyRejectsMissingTaskBoardStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	hooks := filepath.Join(dir, "hooks.json")
	content := `{
  "hooks": {
    "SessionStart": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}],
    "UserPromptSubmit": [
      {"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-title --workspace-only"}]},
      {"hooks": [{"type": "command", "command": "~/.config/codex/bin/nvim-context"}]}
    ],
    "Stop": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}]
  }
}
`
	if err := os.WriteFile(hooks, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	homeDir := filepath.Join(dir, "userhome")
	createHookBins(t, homeDir)
	var buf bytes.Buffer
	if rc := run(&buf, hooks, homeDir); rc != exitPolicy {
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
    "UserPromptSubmit": [
      {"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-title --workspace-only"}]},
      {"hooks": [{"type": "command", "command": "~/.config/codex/bin/nvim-context"}]},
      {"matcher": "", "hooks": [{"type": "command", "command": "~/.config/claude/hooks/task-board-start"}]}
    ],
    "Stop": [{"matcher": "", "hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}]
  }
}
`
	if err := os.WriteFile(hooks, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	homeDir := filepath.Join(dir, "userhome")
	createHookBins(t, homeDir)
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
    "UserPromptSubmit": [
      {"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-title --workspace-only"}]},
      {"hooks": [{"type": "command", "command": "~/.config/codex/bin/nvim-context"}]},
      {"matcher": "", "hooks": [{"type": "command", "command": "~/.config/claude/hooks/task-board-start"}]}
    ],
    "Stop": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}],
    "SessionEnd": [{"hooks": [{"type": "command", "command": "~/.config/claude/hooks/herdr-task-label"}]}]
  }
}
`
	if err := os.WriteFile(hooks, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	homeDir := filepath.Join(dir, "userhome")
	createHookBins(t, homeDir)
	var buf bytes.Buffer
	if rc := run(&buf, hooks, homeDir); rc != exitPolicy {
		t.Fatalf("rc=%d out=%s", rc, buf.String())
	}
}
