package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunAllProjectsConsolidatesPersonalAndMirrorsTeam(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	repo := filepath.Join(root, "dotfiles")
	home := filepath.Join(root, "home")
	work := filepath.Join(home, "work")

	ruleSrc := filepath.Join(repo, ".cursor", "rules", "personal-agent.mdc")
	if err := os.MkdirAll(filepath.Dir(ruleSrc), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruleSrc, []byte("Read ~/.config/agents/AGENTS.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Personal project with .claude/skills -> consolidated into agents/skills/ + 3 CLI symlinks.
	personal := filepath.Join(work, "my-tool")
	if err := os.MkdirAll(filepath.Join(personal, ".claude", "skills", "deploy"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(personal, ".claude", "skills", "deploy", "SKILL.md"), []byte("# deploy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(personal, "CLAUDE.md"), []byte("# my-tool\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. Team-shared git repo with tracked .claude/skills -> stays in place, mirrored to .agents/skills & .cursor/skills with git exclude.
	team := filepath.Join(work, "team-app")
	if err := os.MkdirAll(filepath.Join(team, ".claude", "skills", "lint"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(team, ".claude", "skills", "lint", "SKILL.md"), []byte("# lint\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(team, "CLAUDE.md"), []byte("# team\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", team}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v %s", args, err, out)
		}
	}
	runGit("init", "-q")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "test")
	runGit("remote", "add", "origin", "git@github.com:cycloud-io/team-app.git")
	runGit("add", "CLAUDE.md", ".claude/skills/lint/SKILL.md")
	runGit("commit", "-q", "-m", "init")

	opts := options{repo: repo, home: home, checkOnly: false}
	var out, errBuf bytes.Buffer
	if err := runAllProjects(&out, &errBuf, opts, []string{work}); err != nil {
		t.Fatalf("sync failed: %v stderr=%s", err, errBuf.String())
	}

	// Verify personal project consolidated under agents/skills/ and linked for all 3 CLIs.
	if _, err := os.Stat(filepath.Join(personal, "agents", "skills", "deploy", "SKILL.md")); err != nil {
		t.Fatalf("personal canonical skill missing: %v", err)
	}
	for _, rel := range []string{".claude/skills", ".agents/skills", ".cursor/skills"} {
		target, err := os.Readlink(filepath.Join(personal, rel))
		if err != nil || target != filepath.Join("..", "agents", "skills") {
			t.Fatalf("personal %s -> %q (err=%v), want ../agents/skills", rel, target, err)
		}
	}
	if !isRealFile(filepath.Join(personal, "AGENTS.md")) {
		t.Fatal("personal CLAUDE.md was not consolidated to real AGENTS.md")
	}
	if pathExists(filepath.Join(personal, "CLAUDE.md")) {
		t.Fatal("personal redundant CLAUDE.md should be removed")
	}

	// Verify team repo kept .claude/skills untouched, mirrored to .agents/skills & .cursor/skills, and kept git status clean.
	if !isRealDir(filepath.Join(team, ".claude", "skills")) {
		t.Fatal("team .claude/skills should remain a real directory")
	}
	if _, err := os.Stat(filepath.Join(team, ".cursor", "skills", "lint", "SKILL.md")); err != nil {
		t.Fatalf("team .cursor/skills mirror missing: %v", err)
	}
	if pathExists(filepath.Join(team, "AGENTS.md")) {
		t.Fatal("team repo should not get redundant AGENTS.md symlink")
	}
	statusOut, err := exec.Command("git", "-C", team, "status", "--porcelain").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(statusOut)) != "" {
		t.Fatalf("team repo git status polluted:\n%s", statusOut)
	}

	// Re-run in -check mode -> must pass with zero drift!
	opts.checkOnly = true
	out.Reset()
	errBuf.Reset()
	if err := runAllProjects(&out, &errBuf, opts, []string{work}); err != nil {
		t.Fatalf("check failed after sync: %v stderr=%s", err, errBuf.String())
	}
}
