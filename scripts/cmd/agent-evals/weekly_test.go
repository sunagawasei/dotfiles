package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func setupWeeklyFixture(t *testing.T) (repo, stateDir string) {
	t.Helper()
	root := t.TempDir()
	repo = filepath.Join(root, "repo")
	stateDir = filepath.Join(root, "state")

	mustWrite := func(rel, body string) {
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("agents/AGENTS.md", `# Protected Header

- Permanent rule: never touch this.

<!-- agent-evals:prunable-start -->
## モデル補足

- **A**: line A
- **B**: line B
<!-- agent-evals:prunable-end -->

Footer kept intact.
`)
	mustWrite("agent-evals/prunable.json", `{
  "target": "agents/AGENTS.md",
  "candidates": [
    {
      "id": "cand-a",
      "case": "case-a",
      "line": "- **A**: line A",
      "must_match_all": ["PASS_A"]
    },
    {
      "id": "cand-b",
      "case": "case-b",
      "line": "- **B**: line B",
      "must_match_all": ["PASS_B"]
    },
    {
      "id": "cand-gone",
      "case": "case-a",
      "line": "- **GONE**: already removed",
      "must_match_all": ["PASS_A"]
    }
  ]
}`)
	mustWrite("agent-evals/prompts/case-a.txt", "Prompt A")
	mustWrite("agent-evals/prompts/case-b.txt", "Prompt B")
	return repo, stateDir
}

func TestRunWeeklyApplyPrunesOnlyPassingLines(t *testing.T) {
	t.Parallel()
	repo, stateDir := setupWeeklyFixture(t)

	runner := func(_ context.Context, _, _, docBody, prompt string) (string, error) {
		if prompt == "Prompt A" {
			if strings.Contains(docBody, "line A") {
				t.Errorf("expected line A to be omitted during eval")
			}
			return "Model naturally produced PASS_A", nil
		}
		return "Model missed B", nil
	}

	fixedNow := func() time.Time { return time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC) }
	err := runWeekly(weeklyOptions{
		repo:     repo,
		stateDir: stateDir,
		agent:    "claude",
		apply:    true,
		runner:   runner,
		now:      fixedNow,
	})
	if err != nil {
		t.Fatalf("runWeekly failed: %v", err)
	}

	gotBytes, err := os.ReadFile(filepath.Join(repo, "agents", "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)
	if strings.Contains(got, "- **A**: line A") {
		t.Fatalf("expected line A to be pruned:\n%s", got)
	}
	if !strings.Contains(got, "- **B**: line B") {
		t.Fatalf("expected line B to be kept:\n%s", got)
	}
	if !strings.Contains(got, "Permanent rule: never touch this.") || !strings.Contains(got, "Footer kept intact.") {
		t.Fatalf("protected sections were modified:\n%s", got)
	}

	reportBytes, err := os.ReadFile(filepath.Join(stateDir, "weekly-2026-12-29-080000.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rep weeklyReport
	if err := json.Unmarshal(reportBytes, &rep); err != nil {
		t.Fatal(err)
	}
	if !rep.Applied {
		t.Fatalf("expected Applied=true")
	}
	wantStatuses := map[string]string{"cand-a": "pruned", "cand-b": "kept", "cand-gone": "already_absent"}
	for _, r := range rep.Results {
		if wantStatuses[r.ID] != r.Status {
			t.Errorf("candidate %s: got %q, want %q", r.ID, r.Status, wantStatuses[r.ID])
		}
	}
}

func TestRunWeeklyDryRunDoesNotModifyFile(t *testing.T) {
	t.Parallel()
	repo, stateDir := setupWeeklyFixture(t)
	origBytes, err := os.ReadFile(filepath.Join(repo, "agents", "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}

	runner := func(_ context.Context, _, _, _, _ string) (string, error) {
		return "PASS_A PASS_B", nil
	}
	err = runWeekly(weeklyOptions{
		repo:     repo,
		stateDir: stateDir,
		agent:    "claude",
		apply:    false,
		runner:   runner,
	})
	if err != nil {
		t.Fatalf("runWeekly dry-run failed: %v", err)
	}

	afterBytes, err := os.ReadFile(filepath.Join(repo, "agents", "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(afterBytes) != string(origBytes) {
		t.Fatalf("dry-run modified AGENTS.md")
	}
}

func TestSplitPrunableRequiresBothMarkers(t *testing.T) {
	t.Parallel()
	if _, _, _, err := splitPrunable("no markers"); err == nil {
		t.Fatal("expected error for missing markers")
	}
	if _, _, _, err := splitPrunable(prunableEndMarker + "\n" + prunableStartMarker); err == nil {
		t.Fatal("expected error for misordered markers")
	}
}
