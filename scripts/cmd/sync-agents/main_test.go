package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupFixture(t *testing.T) (repo, home, codexHome string) {
	t.Helper()
	root := t.TempDir()
	repo = filepath.Join(root, "repo")
	home = filepath.Join(root, "home")
	codexHome = filepath.Join(root, "codex-home")

	mustMkdir := func(p string) {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite := func(p, body string) {
		mustMkdir(filepath.Dir(p))
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite(filepath.Join(repo, "agents", "AGENTS.md"), "# Global\n")
	mustWrite(filepath.Join(repo, "agents", "manifest.json"), `{
  "agents_md": "agents/AGENTS.md",
  "skills_dir": "agents/skills",
  "skills": ["alpha", "beta"]
}`)
	mustWrite(filepath.Join(repo, "agents", "skills", "alpha", "SKILL.md"), "---\nname: alpha\n---\n")
	mustWrite(filepath.Join(repo, "agents", "skills", "beta", "SKILL.md"), "---\nname: beta\n---\n")
	// Unmanaged external skill that must stay untouched.
	mustWrite(filepath.Join(repo, "agents", "skills", "external-only", "SKILL.md"), "---\nname: external-only\n---\n")
	mustWrite(filepath.Join(repo, "claude", "CLAUDE.md"), "@~/.config/agents/AGENTS.md\n")
	mustWrite(filepath.Join(repo, "codex", "AGENTS.md"), "Read ~/.config/agents/AGENTS.md\n")
	mustWrite(filepath.Join(repo, ".cursor", "rules", "personal-agent.mdc"), "Read ~/.config/agents/AGENTS.md\n")
	mustMkdir(filepath.Join(home, ".cursor", "skills", "agmsg"))
	mustWrite(filepath.Join(home, ".cursor", "skills", "agmsg", "SKILL.md"), "cursor agmsg\n")
	return repo, home, codexHome
}

func TestSyncAndCheckIdempotent(t *testing.T) {
	t.Parallel()
	repo, home, codexHome := setupFixture(t)
	opts := options{
		repo:       repo,
		home:       home,
		codexHome:  codexHome,
		checkOnly:  false,
		checkGit:   false,
		checkHooks: false,
	}

	var out, errBuf bytes.Buffer
	if err := run(&out, &errBuf, opts); err != nil {
		t.Fatalf("first sync failed: %v stderr=%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "synced 2 skills") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}

	// Second sync should update 0 links.
	out.Reset()
	errBuf.Reset()
	if err := run(&out, &errBuf, opts); err != nil {
		t.Fatalf("second sync failed: %v stderr=%s", err, errBuf.String())
	}
	if !strings.Contains(out.String(), "0 link(s) updated") {
		t.Fatalf("expected idempotent sync, got: %s", out.String())
	}

	// Check mode passes cleanly.
	opts.checkOnly = true
	out.Reset()
	errBuf.Reset()
	if err := run(&out, &errBuf, opts); err != nil {
		t.Fatalf("check failed: %v stderr=%s", err, errBuf.String())
	}

	// Unmanaged external skill was NOT linked, and agmsg was preserved.
	if _, err := os.Lstat(filepath.Join(home, ".cursor", "skills", "external-only")); !os.IsNotExist(err) {
		t.Fatalf("unmanaged skill should not be linked")
	}
	if _, err := os.Stat(filepath.Join(home, ".cursor", "skills", "agmsg", "SKILL.md")); err != nil {
		t.Fatalf("agmsg skill should be preserved: %v", err)
	}
}

func TestCheckDetectsSymlinkDriftAndRelinksOnSync(t *testing.T) {
	t.Parallel()
	repo, home, codexHome := setupFixture(t)
	oldLink := filepath.Join(home, ".cursor", "skills", "alpha")
	if err := os.MkdirAll(filepath.Dir(oldLink), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(repo, "claude", "skills", "alpha"), oldLink); err != nil {
		t.Fatal(err)
	}

	opts := options{repo: repo, home: home, codexHome: codexHome, checkOnly: true, checkGit: false, checkHooks: false}
	var out, errBuf bytes.Buffer
	if err := run(&out, &errBuf, opts); err == nil {
		t.Fatal("expected drift error")
	}
	if !strings.Contains(errBuf.String(), "symlink drift") {
		t.Fatalf("expected symlink drift message, got: %s", errBuf.String())
	}

	opts.checkOnly = false
	out.Reset()
	errBuf.Reset()
	if err := run(&out, &errBuf, opts); err != nil {
		t.Fatalf("sync failed: %v stderr=%s", err, errBuf.String())
	}
	got, err := os.Readlink(oldLink)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(repo, "agents", "skills", "alpha")
	if got != want {
		t.Fatalf("got target %q, want %q", got, want)
	}
}

func TestSyncRefusesToOverwriteRealDirectory(t *testing.T) {
	t.Parallel()
	repo, home, codexHome := setupFixture(t)
	realDir := filepath.Join(home, ".cursor", "skills", "alpha")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}

	opts := options{repo: repo, home: home, codexHome: codexHome, checkOnly: false, checkGit: false, checkHooks: false}
	var out, errBuf bytes.Buffer
	if err := run(&out, &errBuf, opts); err == nil {
		t.Fatal("expected conflict error")
	}
	if !strings.Contains(errBuf.String(), "conflict (not a symlink)") {
		t.Fatalf("expected conflict message, got: %s", errBuf.String())
	}
}

func TestCheckCodexHooksParity(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	pub := filepath.Join(dir, "hooks.public.json")
	user := filepath.Join(dir, "hooks.json")

	pubBody := `{
  "hooks": {
    "UserPromptSubmit": [
      {"matcher": "", "hooks": [{"type": "command", "command": "~/.config/claude/hooks/task-board-start", "timeout": 5}]}
    ]
  }
}`
	if err := os.WriteFile(pub, []byte(pubBody), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(user, []byte(`{"hooks":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	issues := checkCodexHooksParity(pub, user)
	if len(issues) != 1 || !strings.Contains(issues[0], "task-board-start") {
		t.Fatalf("expected task-board-start drift, got: %v", issues)
	}

	if err := os.WriteFile(user, []byte(pubBody), 0o644); err != nil {
		t.Fatal(err)
	}
	if issues := checkCodexHooksParity(pub, user); len(issues) != 0 {
		t.Fatalf("expected no drift, got: %v", issues)
	}
}

func TestCursorHooksParity(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	pub := write("pub.json", `{"hooks":{"sessionStart":[{"command":"a","timeout":5}]}}`)
	user := write("user.json", `{"hooks":{"sessionStart":[{"command":"other"},{"command":"a","timeout":5}]}}`)
	if got := checkCursorHooksParity(pub, user); len(got) != 0 {
		t.Errorf("unmanaged hooks must be kept: %v", got)
	}
	if got := checkCursorHooksParity(pub, write("none.json", `{"hooks":{}}`)); len(got) != 1 {
		t.Errorf("missing hook: %v", got)
	}
	narrowed := write("narrow.json", `{"hooks":{"sessionStart":[{"command":"a","timeout":5,"matcher":"x"}]}}`)
	if got := checkCursorHooksParity(pub, narrowed); len(got) != 1 {
		t.Errorf("matcher drift: %v", got)
	}
	if got := checkCursorHooksParity(filepath.Join(dir, "absent.json"), user); len(got) != 1 {
		t.Errorf("missing public template: %v", got)
	}
}
