package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sid = "db9b2bfd-7cad-4fef-96d7-cf7c0d479ebe"

func call(t *testing.T, event, tool, path, content string) string {
	t.Helper()
	in, _ := json.Marshal(map[string]any{
		"session_id": sid, "hook_event_name": event, "tool_name": tool,
		"tool_input": map[string]any{"file_path": path, "content": content},
	})
	var out bytes.Buffer
	run(bytes.NewReader(in), &out)
	return out.String()
}

func tasksDir(t *testing.T) string {
	d := filepath.Join(t.TempDir(), ".claude", "tasks")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestWriteNew(t *testing.T) {
	d := tasksDir(t)
	p := filepath.Join(d, "x.json")
	for name, c := range map[string]string{
		"missing": `{"tasks":[]}`,
		"null":    `{"session":null,"tasks":[]}`,
		"empty":   `{"session":"","tasks":[]}`,
		"other":   `{"session":"session-0f692c4e","tasks":[]}`,
	} {
		if got := call(t, "PreToolUse", "Write", p, c); !strings.Contains(got, `"deny"`) || !strings.Contains(got, "session-db9b2bfd") {
			t.Errorf("%s: want deny with hint, got %q", name, got)
		}
	}
	for name, c := range map[string]string{
		"exact":    `{"session":"session-db9b2bfd","tasks":[]}`,
		"contains": `{"session":"cc session-db9b2bfd x","tasks":[]}`,
		"broken":   `{not json`,
	} {
		if got := call(t, "PreToolUse", "Write", p, c); got != "" {
			t.Errorf("%s: want allow, got %q", name, got)
		}
	}
}

func TestWriteExisting(t *testing.T) {
	p := filepath.Join(tasksDir(t), "x.json")
	os.WriteFile(p, []byte(`{"session":"session-0f692c4e"}`), 0o644)
	if got := call(t, "PreToolUse", "Write", p, `{"session":"session-0f692c4e","tasks":[]}`); got != "" {
		t.Errorf("other session's list must stay writable: %q", got)
	}
	if got := call(t, "PreToolUse", "Write", p, `{"tasks":[]}`); !strings.Contains(got, `"deny"`) {
		t.Errorf("dropping session must be denied: %q", got)
	}
}

func TestSkipped(t *testing.T) {
	d := tasksDir(t)
	for _, p := range []string{
		filepath.Join(d, "auto.0b3c9dec.json"),
		filepath.Join(d, "notes.md"),
		filepath.Join(d, "sub", "x.json"),
		filepath.Join(t.TempDir(), "tasks", "x.json"),
	} {
		if got := call(t, "PreToolUse", "Write", p, `{"tasks":[]}`); got != "" {
			t.Errorf("%s: unexpected %q", p, got)
		}
	}
}

func TestEdit(t *testing.T) {
	p := filepath.Join(tasksDir(t), "x.json")
	os.WriteFile(p, []byte(`{"tasks":[]}`), 0o644)
	if got := call(t, "PostToolUse", "Edit", p, ""); !strings.Contains(got, `"block"`) {
		t.Errorf("want block: %q", got)
	}
	os.WriteFile(p, []byte(`{"session":"session-0f692c4e","tasks":[]}`), 0o644)
	if got := call(t, "PostToolUse", "Edit", p, ""); got != "" {
		t.Errorf("want allow: %q", got)
	}
}
