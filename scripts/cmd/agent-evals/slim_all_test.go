package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIsPersonalOrigin(t *testing.T) {
	t.Parallel()
	cases := []struct {
		origin string
		want   bool
	}{
		{"", true},
		{"git@github.com:sunagawasei/dotfiles.git", true},
		{"https://github.com/sunagawasei/agmsg.git", true},
		{"git@github.com:cycloud-io/cycloud-docs.git", false},
		{"git@github.com:ogulcancelik/herdr.git", false},
	}
	for _, tc := range cases {
		if got := isPersonalOrigin(tc.origin); got != tc.want {
			t.Errorf("isPersonalOrigin(%q) = %v, want %v", tc.origin, got, tc.want)
		}
	}
}

func TestNormalizeAndValidateSlimOutput(t *testing.T) {
	t.Parallel()
	orig := "# Rules\n\n@AGENTS.md\n\n- keep\n- verbose\n"
	fenced := "```markdown\n# Rules\n\n@AGENTS.md\n\n- keep\n```"
	got := normalizeSlimOutput(fenced)
	if strings.HasPrefix(got, "```") || !strings.Contains(got, "@AGENTS.md") {
		t.Fatalf("unexpected normalized output: %q", got)
	}
	if err := validateSlimOutput(orig, got); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if err := validateSlimOutput(orig, "# Rules\n\n- keep\n"); err == nil {
		t.Fatal("expected error when @AGENTS.md directive was dropped")
	}
}

func TestRunSlimAllSkipsTeamTrackedAndBacksUpPersonal(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	stateDir := filepath.Join(root, "state")

	// 1. Personal non-git file (20 lines) -> should be slimmed and backed up.
	personalFile := filepath.Join(root, "work", "CLAUDE.md")
	if err := os.MkdirAll(filepath.Dir(personalFile), 0o755); err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	sb.WriteString("# Work\n")
	for range 19 {
		sb.WriteString("- line\n")
	}
	if err := os.WriteFile(personalFile, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. Team-tracked repo file -> should be skipped.
	teamRepo := filepath.Join(root, "work", "team-app")
	if err := os.MkdirAll(teamRepo, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", teamRepo}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v %s", args, err, out)
		}
	}
	runGit("init", "-q")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "test")
	runGit("remote", "add", "origin", "git@github.com:cycloud-io/team-app.git")
	teamFile := filepath.Join(teamRepo, "CLAUDE.md")
	if err := os.WriteFile(teamFile, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "CLAUDE.md")
	runGit("commit", "-q", "-m", "init")

	// 3. Untracked CLAUDE.local.md inside team repo -> should be slimmed!
	localFile := filepath.Join(teamRepo, "CLAUDE.local.md")
	if err := os.WriteFile(localFile, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	runner := func(_ context.Context, _, _, _, _ string) (string, error) {
		return "# Slimmed\n- kept 1\n- kept 2\n- kept 3\n- kept 4\n- kept 5\n", nil
	}
	err := runSlimAll(slimAllOptions{
		roots:       []string{filepath.Join(root, "work")},
		stateDir:    stateDir,
		agent:       "claude",
		model:       "sonnet",
		apply:       true,
		concurrency: 2,
		minLines:    15,
		runner:      runner,
		now:         func() time.Time { return time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("runSlimAll failed: %v", err)
	}

	gotPersonal, _ := os.ReadFile(personalFile)
	if countLines(string(gotPersonal)) != 6 {
		t.Fatalf("personalFile not slimmed: %d lines", countLines(string(gotPersonal)))
	}
	gotLocal, _ := os.ReadFile(localFile)
	if countLines(string(gotLocal)) != 6 {
		t.Fatalf("localFile not slimmed: %d lines", countLines(string(gotLocal)))
	}
	gotTeam, _ := os.ReadFile(teamFile)
	if countLines(string(gotTeam)) != 20 {
		t.Fatalf("teamFile should NOT be modified: got %d lines", countLines(string(gotTeam)))
	}
}
