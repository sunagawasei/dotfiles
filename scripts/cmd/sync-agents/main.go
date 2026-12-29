// Command sync-agents distributes shared AGENTS.md and skills from agents/ to
// Claude Code, Codex, and Cursor Agent, and detects drift with -check.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

type manifest struct {
	AgentsMD  string   `json:"agents_md"`
	SkillsDir string   `json:"skills_dir"`
	Skills    []string `json:"skills"`
}

type options struct {
	repo       string
	home       string
	codexHome  string
	checkOnly  bool
	checkGit   bool
	checkHooks bool
}

func main() {
	checkOnly := flag.Bool("check", false, "detect drift without modifying files")
	allProjects := flag.Bool("all-projects", false, "also sync/check all projects under -project-roots (default: ~/poc,~/work)")
	projectRootsFlag := flag.String("project-roots", "", "comma-separated project parent directories for -all-projects")
	repoFlag := flag.String("repo", "", "dotfiles repository root")
	homeFlag := flag.String("home", "", "user home directory")
	skipHooks := flag.Bool("skip-hooks", false, "skip Codex hooks parity check")
	flag.Parse()

	home := *homeFlag
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "sync-agents:", err)
			os.Exit(1)
		}
	}
	repo := *repoFlag
	if repo == "" {
		repo = detectRepoRoot(home)
	}
	codexHome := os.Getenv("CODEX_HOME")
	if codexHome == "" {
		codexHome = filepath.Join(home, ".codex")
	}

	opts := options{
		repo:       repo,
		home:       home,
		codexHome:  codexHome,
		checkOnly:  *checkOnly,
		checkGit:   true,
		checkHooks: !*skipHooks,
	}
	if err := run(os.Stdout, os.Stderr, opts); err != nil {
		fmt.Fprintln(os.Stderr, "sync-agents:", err)
		os.Exit(1)
	}
	if *allProjects {
		var roots []string
		if strings.TrimSpace(*projectRootsFlag) != "" {
			for p := range strings.SplitSeq(*projectRootsFlag, ",") {
				if trimmed := strings.TrimSpace(p); trimmed != "" {
					roots = append(roots, trimmed)
				}
			}
		}
		if err := runAllProjects(os.Stdout, os.Stderr, opts, roots); err != nil {
			fmt.Fprintln(os.Stderr, "sync-agents:", err)
			os.Exit(1)
		}
	}
}

func detectRepoRoot(home string) string {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err == nil {
		root := strings.TrimSpace(string(out))
		if _, err := os.Stat(filepath.Join(root, "agents", "manifest.json")); err == nil {
			return root
		}
	}
	return filepath.Join(home, ".config")
}

func run(stdout, stderr io.Writer, opts options) error {
	mPath := filepath.Join(opts.repo, "agents", "manifest.json")
	raw, err := os.ReadFile(mPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", mPath, err)
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return fmt.Errorf("parse %s: %w", mPath, err)
	}
	if m.AgentsMD == "" {
		m.AgentsMD = "agents/AGENTS.md"
	}
	if m.SkillsDir == "" {
		m.SkillsDir = "agents/skills"
	}

	issues := []string{}
	changed := 0

	// 1. Validate canonical files exist.
	canonicalAgents := filepath.Join(opts.repo, m.AgentsMD)
	if _, err := os.Stat(canonicalAgents); err != nil {
		issues = append(issues, fmt.Sprintf("missing canonical AGENTS.md: %s", canonicalAgents))
	}
	seen := map[string]bool{}
	for _, skill := range m.Skills {
		if seen[skill] {
			issues = append(issues, fmt.Sprintf("duplicate skill in manifest: %s", skill))
			continue
		}
		seen[skill] = true
		skillFile := filepath.Join(opts.repo, m.SkillsDir, skill, "SKILL.md")
		if _, err := os.Stat(skillFile); err != nil {
			issues = append(issues, fmt.Sprintf("missing canonical skill: %s", skillFile))
		}
	}

	// 2. Compare manifest against git-tracked agents/skills/*/SKILL.md (in -check mode).
	if opts.checkGit && opts.checkOnly {
		tracked, err := gitTrackedSkills(opts.repo, m.SkillsDir)
		if err == nil && tracked != nil {
			want := append([]string(nil), m.Skills...)
			sort.Strings(want)
			sort.Strings(tracked)
			for _, s := range tracked {
				if !slices.Contains(want, s) {
					issues = append(issues, fmt.Sprintf("tracked skill missing from manifest.json: %s", s))
				}
			}
			for _, s := range want {
				if !slices.Contains(tracked, s) {
					issues = append(issues, fmt.Sprintf("manifest skill not git-tracked under %s/: %s", m.SkillsDir, s))
				}
			}
		}
	}

	// 3. Entrypoint symlinks and reference markers.
	linkTargets := []struct {
		link   string
		target string
	}{
		{filepath.Join(opts.repo, "codex", "skills"), "../claude/skills"},
	}
	for _, skill := range m.Skills {
		absCanonical := filepath.Join(opts.repo, m.SkillsDir, skill)
		linkTargets = append(linkTargets,
			struct{ link, target string }{
				filepath.Join(opts.repo, "claude", "skills", skill),
				filepath.Join("..", "..", m.SkillsDir, skill),
			},
			struct{ link, target string }{
				filepath.Join(opts.home, ".agents", "skills", skill),
				absCanonical,
			},
			struct{ link, target string }{
				filepath.Join(opts.home, ".cursor", "skills", skill),
				absCanonical,
			},
		)
	}

	for _, lt := range linkTargets {
		didChange, issue := ensureSymlink(lt.link, lt.target, opts.checkOnly)
		if didChange {
			changed++
		}
		if issue != "" {
			issues = append(issues, issue)
		}
	}

	// 4. Verify CLI entrypoint reference markers.
	markers := []struct {
		path   string
		marker string
	}{
		{filepath.Join(opts.repo, "claude", "CLAUDE.md"), "agents/AGENTS.md"},
		{filepath.Join(opts.repo, "codex", "AGENTS.md"), "agents/AGENTS.md"},
		{filepath.Join(opts.repo, ".cursor", "rules", "personal-agent.mdc"), "agents/AGENTS.md"},
	}
	for _, mk := range markers {
		b, err := os.ReadFile(mk.path)
		if err != nil {
			issues = append(issues, fmt.Sprintf("missing entrypoint %s: %v", mk.path, err))
			continue
		}
		if !strings.Contains(string(b), mk.marker) {
			issues = append(issues, fmt.Sprintf("entrypoint %s missing reference %q", mk.path, mk.marker))
		}
	}

	// 5. Scan for broken symlinks across managed directories.
	scanDirs := []string{
		filepath.Join(opts.repo, "claude", "skills"),
		filepath.Join(opts.repo, "codex", "skills"),
		filepath.Join(opts.home, ".agents", "skills"),
		filepath.Join(opts.home, ".cursor", "skills"),
	}
	for _, dir := range scanDirs {
		issues = append(issues, findBrokenSymlinks(dir)...)
	}

	// 6. Verify Codex and Cursor hooks parity with their public templates.
	if opts.checkHooks {
		pubPath := filepath.Join(opts.repo, "codex", "hooks.public.json")
		userPath := filepath.Join(opts.codexHome, "hooks.json")
		if _, err := os.Stat(pubPath); err == nil {
			issues = append(issues, checkCodexHooksParity(pubPath, userPath)...)
		}
		issues = append(issues, checkCursorHooksParity(
			filepath.Join(opts.repo, "cursor", "hooks.public.json"), filepath.Join(opts.home, ".cursor", "hooks.json"))...)
	}

	if len(issues) > 0 {
		for _, issue := range issues {
			_, _ = fmt.Fprintln(stderr, "drift:", issue)
		}
		return fmt.Errorf("%d drift issue(s) found", len(issues))
	}
	if opts.checkOnly {
		_, _ = fmt.Fprintf(stdout, "ok: %d skills synced across Claude Code, Codex, and Cursor Agent\n", len(m.Skills))
	} else {
		_, _ = fmt.Fprintf(stdout, "ok: synced %d skills (%d link(s) updated)\n", len(m.Skills), changed)
	}
	return nil
}

func ensureSymlink(linkPath, wantTarget string, checkOnly bool) (changed bool, issue string) {
	fi, err := os.Lstat(linkPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return false, fmt.Sprintf("stat %s: %v", linkPath, err)
		}
		if checkOnly {
			return false, fmt.Sprintf("missing symlink: %s -> %s", linkPath, wantTarget)
		}
		if err := os.MkdirAll(filepath.Dir(linkPath), 0o755); err != nil {
			return false, fmt.Sprintf("mkdir %s: %v", filepath.Dir(linkPath), err)
		}
		if err := os.Symlink(wantTarget, linkPath); err != nil {
			return false, fmt.Sprintf("symlink %s -> %s: %v", linkPath, wantTarget, err)
		}
		return true, ""
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		return false, fmt.Sprintf("conflict (not a symlink): %s", linkPath)
	}
	cur, err := os.Readlink(linkPath)
	if err != nil {
		return false, fmt.Sprintf("readlink %s: %v", linkPath, err)
	}
	if cur == wantTarget {
		return false, ""
	}
	if checkOnly {
		return false, fmt.Sprintf("symlink drift: %s -> %s (want %s)", linkPath, cur, wantTarget)
	}
	if err := os.Remove(linkPath); err != nil {
		return false, fmt.Sprintf("remove %s: %v", linkPath, err)
	}
	if err := os.Symlink(wantTarget, linkPath); err != nil {
		return false, fmt.Sprintf("relink %s -> %s: %v", linkPath, wantTarget, err)
	}
	return true, ""
}

func gitTrackedSkills(repo, skillsDir string) ([]string, error) {
	if _, err := os.Stat(filepath.Join(repo, ".git")); err != nil {
		return nil, nil
	}
	pattern := filepath.ToSlash(filepath.Join(skillsDir, "*", "SKILL.md"))
	cmd := exec.Command("git", "-C", repo, "ls-files", pattern)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	prefix := filepath.ToSlash(skillsDir) + "/"
	suffix := "/SKILL.md"
	var res []string
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(line, prefix); ok {
			if name, ok := strings.CutSuffix(rest, suffix); ok && !strings.Contains(name, "/") {
				res = append(res, name)
			}
		}
	}
	return res, nil
}

func findBrokenSymlinks(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var broken []string
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink == 0 {
			continue
		}
		p := filepath.Join(dir, entry.Name())
		target, err := os.Readlink(p)
		if err != nil {
			broken = append(broken, fmt.Sprintf("unreadable symlink: %s", p))
			continue
		}
		resolved := target
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(filepath.Dir(p), resolved)
		}
		if _, err := os.Stat(resolved); err != nil {
			broken = append(broken, fmt.Sprintf("broken symlink: %s -> %s", p, target))
		}
	}
	return broken
}

type hooksDoc struct {
	Hooks map[string][]struct {
		Matcher string `json:"matcher"`
		Hooks   []struct {
			Type    string `json:"type"`
			Command string `json:"command"`
			Timeout int    `json:"timeout"`
		} `json:"hooks"`
	} `json:"hooks"`
}

func checkCodexHooksParity(publicPath, userPath string) []string {
	pubRaw, err := os.ReadFile(publicPath)
	if err != nil {
		return []string{fmt.Sprintf("read %s: %v", publicPath, err)}
	}
	var pub hooksDoc
	if err := json.Unmarshal(pubRaw, &pub); err != nil {
		return []string{fmt.Sprintf("parse %s: %v", publicPath, err)}
	}
	userRaw, err := os.ReadFile(userPath)
	if err != nil {
		return []string{fmt.Sprintf("codex hooks missing (%s): run cd scripts && go run ./cmd/install-codex-hooks", userPath)}
	}
	var user hooksDoc
	if err := json.Unmarshal(userRaw, &user); err != nil {
		return []string{fmt.Sprintf("parse %s: %v", userPath, err)}
	}

	var issues []string
	events := make([]string, 0, len(pub.Hooks))
	for ev := range pub.Hooks {
		events = append(events, ev)
	}
	sort.Strings(events)

	for _, ev := range events {
		for _, pg := range pub.Hooks[ev] {
			for _, ph := range pg.Hooks {
				wantCmd := strings.TrimSpace(ph.Command)
				matched := false
				for _, ug := range user.Hooks[ev] {
					if ug.Matcher != pg.Matcher {
						continue
					}
					for _, uh := range ug.Hooks {
						if uh.Type == ph.Type && strings.TrimSpace(uh.Command) == wantCmd && uh.Timeout == ph.Timeout {
							matched = true
							break
						}
					}
					if matched {
						break
					}
				}
				if !matched {
					issues = append(issues, fmt.Sprintf("codex hooks.%s missing/drifted %q (matcher=%q timeout=%d) — run cd scripts && go run ./cmd/install-codex-hooks", ev, wantCmd, pg.Matcher, ph.Timeout))
				}
			}
		}
	}
	return issues
}

type cursorHooks struct {
	Hooks map[string][]cursorHook `json:"hooks"`
}

type cursorHook struct {
	Matcher string `json:"matcher"`
	Command string `json:"command"`
	Timeout int    `json:"timeout"`
}

// checkCursorHooksParity requires every public hook in the user file; other hooks there are left alone.
func checkCursorHooksParity(publicPath, userPath string) []string {
	var pub, user cursorHooks
	for _, f := range []struct {
		path string
		doc  *cursorHooks
	}{{publicPath, &pub}, {userPath, &user}} {
		raw, err := os.ReadFile(f.path)
		if err == nil {
			err = json.Unmarshal(raw, f.doc)
		}
		if err != nil {
			return []string{fmt.Sprintf("cursor hooks %s: %v", f.path, err)}
		}
	}
	if len(pub.Hooks) == 0 {
		return []string{fmt.Sprintf("cursor hooks %s: no hooks defined", publicPath)}
	}
	var issues []string
	for _, event := range slices.Sorted(maps.Keys(pub.Hooks)) {
		for _, want := range pub.Hooks[event] {
			if !slices.Contains(user.Hooks[event], want) {
				issues = append(issues, fmt.Sprintf("cursor hooks.%s missing/drifted %q (matcher=%q timeout=%d) in %s", event, want.Command, want.Matcher, want.Timeout, userPath))
			}
		}
	}
	return issues
}
