package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestWorkflowLabel(t *testing.T) {
	for _, tc := range []struct {
		status workflowStatus
		second int64
		want   string
	}{
		{workflowStatus{}, 0, ""},
		{workflowStatus{"sending", "owner", "codex-review", ""}, 0, "󰇮· Review"},
		{workflowStatus{"sending", "codex-review", "finding-triage", ""}, 1, "Review ·󰇮 Triage"},
		{workflowStatus{"waiting", "owner", "codex-review", ""}, 0, "󰇮· Review"},
		{workflowStatus{"waiting", "codex-review", "finding-triage", ""}, 1, "Review ·󰇮 Triage"},
		{workflowStatus{"working", "owner", "codex-review", ""}, 0, "󰇮· Review"},
		{workflowStatus{"working", "owner", "codex-review", ""}, 1, "·󰇮 Review"},
		{workflowStatus{"working", "codex-review", "finding-triage", ""}, 1, "Review ·󰇮 Triage"},
		{workflowStatus{"working", "owner", "finding-triage", ""}, 0, "󰇮· Triage"},
		{workflowStatus{"result", "finding-triage", "owner", ""}, 0, ""},
		{workflowStatus{"interrupted", "owner", "codex-review", ""}, 0, ""},
		{workflowStatus{"unknown", "owner", "codex-review", ""}, 0, ""},
		{workflowStatus{"waiting", "codex-review", "codex-research", "work-request"}, 1, "·󰇮 Research"},
		{workflowStatus{"working", "owner", "codex-research", "work-request"}, 0, "󰇮· Research"},
		{workflowStatus{"working", "owner", "codex-research", "work-request"}, 1, "·󰇮 Research"},
		{workflowStatus{"working", "owner", "another-role", "work-request"}, 2, "◲ another-role"},
		{workflowStatus{"result", "codex-research", "owner", "work-result"}, 0, ""},
		{workflowStatus{"unknown", "another-role", "owner", "work-result"}, 0, ""},
	} {
		if got := tc.status.label(time.Unix(tc.second, 0)); got != tc.want {
			t.Errorf("label for %+v = %q, want %q", tc.status, got, tc.want)
		}
	}
}

func TestDisplayDirectory(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"/Users/me", "~"},
		{"/Users/me/.herdr/worktrees/test", "~/.herdr/worktrees/test"},
		{"/Users/me/..work", "~/..work"},
		{"/Users/me-too/project", "/Users/me-too/project"},
		{"/private/tmp/project", "/private/tmp/project"},
	} {
		if got := displayDirectory(tc.path, "/Users/me"); got != tc.want {
			t.Errorf("displayDirectory(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestCachedOutput(t *testing.T) {
	dir := t.TempDir()
	calls, reply := 0, `{"state":"a"}`
	load := func() []byte { calls++; return []byte(reply) }
	get := func(name string, ttl time.Duration) string {
		return string(cachedOutput(filepath.Join(dir, name), ttl, load))
	}
	get("one", time.Minute)
	reply = `{"state":"b"}`
	if got := get("one", time.Minute); got != `{"state":"a"}` || calls != 1 {
		t.Fatalf("within ttl: %q calls=%d", got, calls)
	}
	if got := get("two", time.Minute); got != reply {
		t.Fatalf("other session: %q", got)
	}
	if got := get("one", 0); got != reply {
		t.Fatalf("after ttl: %q", got)
	}
	reply, calls = "", 0
	get("three", time.Minute)
	get("three", time.Minute)
	if calls != 2 {
		t.Fatalf("a failure must not be cached: calls=%d", calls)
	}
}
