package main

import (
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
		{workflowStatus{"result", "finding-triage", "owner", ""}, 0, "✔ Triage"},
		{workflowStatus{"interrupted", "owner", "codex-review", ""}, 0, "⊘ Review"},
		{workflowStatus{"unknown", "owner", "codex-review", ""}, 0, "? Review"},
		{workflowStatus{"waiting", "codex-review", "codex-research", "work-request"}, 1, "·󰇮 Research"},
		{workflowStatus{"working", "owner", "codex-research", "work-request"}, 0, "󰇮· Research"},
		{workflowStatus{"working", "owner", "codex-research", "work-request"}, 1, "·󰇮 Research"},
		{workflowStatus{"working", "owner", "another-role", "work-request"}, 2, "◲ another-role"},
		{workflowStatus{"result", "codex-research", "owner", "work-result"}, 0, "✔ Research"},
		{workflowStatus{"unknown", "another-role", "owner", "work-result"}, 0, "? another-role"},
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
