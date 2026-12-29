package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type projectSyncSummary struct {
	ProjectsChecked int
	PersonalMoved   int
	LinksUpdated    int
	Issues          []string
}

func runAllProjects(stdout, stderr io.Writer, opts options, projectRoots []string) error {
	if len(projectRoots) == 0 {
		projectRoots = []string{
			filepath.Join(opts.home, "poc"),
			filepath.Join(opts.home, "work"),
		}
	}

	personalRuleSrc := filepath.Join(opts.repo, ".cursor", "rules", "personal-agent.mdc")
	summary := projectSyncSummary{}

	var projects []string
	for _, root := range projectRoots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			proj := filepath.Join(root, entry.Name())
			if isAgentConfiguredProject(proj) {
				projects = append(projects, proj)
			}
		}
	}
	sort.Strings(projects)

	for _, proj := range projects {
		summary.ProjectsChecked++
		syncProject(proj, personalRuleSrc, opts.checkOnly, &summary)
	}

	if len(summary.Issues) > 0 {
		for _, issue := range summary.Issues {
			_, _ = fmt.Fprintln(stderr, "project-drift:", issue)
		}
		return fmt.Errorf("%d project drift issue(s) across %d project(s)", len(summary.Issues), summary.ProjectsChecked)
	}
	if opts.checkOnly {
		_, _ = fmt.Fprintf(stdout, "ok: %d project(s) synced across Claude Code, Codex, and Cursor Agent\n", summary.ProjectsChecked)
	} else {
		_, _ = fmt.Fprintf(stdout, "ok: synced %d project(s) (%d consolidated to agents/skills/, %d link(s) updated)\n",
			summary.ProjectsChecked, summary.PersonalMoved, summary.LinksUpdated)
	}
	return nil
}

func isAgentConfiguredProject(proj string) bool {
	markers := []string{
		"AGENTS.md",
		"CLAUDE.md",
		"CLAUDE.local.md",
		filepath.Join("agents", "skills"),
		filepath.Join(".claude", "skills"),
		filepath.Join(".claude", "CLAUDE.md"),
		filepath.Join(".agents", "skills"),
		filepath.Join(".cursor", "skills"),
		filepath.Join(".cursor", "rules"),
	}
	for _, rel := range markers {
		if _, err := os.Lstat(filepath.Join(proj, rel)); err == nil {
			return true
		}
	}
	return false
}

func syncProject(proj, personalRuleSrc string, checkOnly bool, summary *projectSyncSummary) {
	isGit := hasGitDir(proj)
	personal := isPersonalProject(proj, isGit)

	// 1. Consolidate skills into agents/skills/ for personal projects, and distribute to all 3 CLIs.
	claudeSkills := filepath.Join(proj, ".claude", "skills")
	codexSkills := filepath.Join(proj, ".agents", "skills")
	cursorSkills := filepath.Join(proj, ".cursor", "skills")
	canonicalSkills := filepath.Join(proj, "agents", "skills")

	if personal {
		if isRealDir(claudeSkills) && !pathExists(canonicalSkills) {
			if checkOnly {
				summary.Issues = append(summary.Issues, fmt.Sprintf("%s: personal project skills not consolidated under agents/skills/", proj))
			} else {
				if err := consolidateSkillsToAgentsDir(proj, claudeSkills, canonicalSkills, isGit); err != nil {
					summary.Issues = append(summary.Issues, fmt.Sprintf("%s: consolidate skills: %v", proj, err))
				} else {
					summary.PersonalMoved++
					summary.LinksUpdated++
				}
			}
		}
		if isRealDir(canonicalSkills) {
			for _, pair := range []struct {
				path    string
				relExcl string
			}{
				{claudeSkills, "/.claude/skills"},
				{codexSkills, "/.agents/skills"},
				{cursorSkills, "/.cursor/skills"},
			} {
				changed, issue := ensureProjectSymlink(proj, pair.path, filepath.Join("..", "agents", "skills"), pair.relExcl, isGit, checkOnly)
				if changed {
					summary.LinksUpdated++
				}
				if issue != "" {
					summary.Issues = append(summary.Issues, issue)
				}
			}
		}
	} else {
		// Team-shared / upstream repo: never move tracked directories; expose existing skills to all 3 CLIs.
		srcPath := firstExistingDir(claudeSkills, codexSkills, cursorSkills)
		if srcPath != "" {
			for _, pair := range []struct {
				path    string
				relExcl string
			}{
				{claudeSkills, "/.claude/skills"},
				{codexSkills, "/.agents/skills"},
				{cursorSkills, "/.cursor/skills"},
			} {
				if pair.path == srcPath {
					continue
				}
				changed, issues := ensureSkillsMirror(proj, srcPath, pair.path, pair.relExcl, isGit, checkOnly)
				summary.LinksUpdated += changed
				summary.Issues = append(summary.Issues, issues...)
			}
		}
	}

	// 2. Project instruction file consolidation:
	// All 3 CLIs natively read AGENTS.md & CLAUDE.md (Claude via claude-md-and-agents-md,
	// Codex via project_doc_fallback_filenames=["CLAUDE.md"], Cursor natively).
	// - Personal projects: unify to AGENTS.md and remove redundant CLAUDE.md symlinks.
	// - Team repos: keep tracked files untouched and remove redundant untracked cross-symlinks.
	agentsMD := filepath.Join(proj, "AGENTS.md")
	claudeMD := filepath.Join(proj, "CLAUDE.md")
	if personal {
		if isRealFile(claudeMD) && (!pathExists(agentsMD) || isSymlinkTo(agentsMD, "CLAUDE.md")) {
			if checkOnly {
				summary.Issues = append(summary.Issues, fmt.Sprintf("%s: personal project still uses CLAUDE.md instead of AGENTS.md", proj))
			} else {
				if err := consolidateClaudeMDToAgentsMD(proj, claudeMD, agentsMD, isGit); err != nil {
					summary.Issues = append(summary.Issues, fmt.Sprintf("%s: consolidate CLAUDE.md: %v", proj, err))
				} else {
					summary.LinksUpdated++
				}
			}
		} else if isRealFile(agentsMD) && isSymlinkTo(claudeMD, "AGENTS.md") {
			if checkOnly {
				summary.Issues = append(summary.Issues, fmt.Sprintf("%s: redundant CLAUDE.md symlink to AGENTS.md", proj))
			} else if err := os.Remove(claudeMD); err != nil {
				summary.Issues = append(summary.Issues, fmt.Sprintf("%s: remove redundant CLAUDE.md: %v", proj, err))
			} else {
				summary.LinksUpdated++
			}
		}
	} else {
		// Remove redundant untracked cross-symlinks previously created for parity.
		for _, pair := range [][2]string{{agentsMD, "CLAUDE.md"}, {claudeMD, "AGENTS.md"}} {
			link, target := pair[0], pair[1]
			if !isSymlinkTo(link, target) {
				continue
			}
			rel := filepath.Base(link)
			if isGit && exec.Command("git", "-C", proj, "ls-files", "--error-unmatch", "--", rel).Run() == nil {
				continue // tracked by team repo: leave untouched
			}
			if checkOnly {
				summary.Issues = append(summary.Issues, fmt.Sprintf("%s: redundant untracked %s -> %s symlink", proj, rel, target))
			} else if err := os.Remove(link); err != nil {
				summary.Issues = append(summary.Issues, fmt.Sprintf("%s: remove redundant %s: %v", proj, rel, err))
			} else {
				summary.LinksUpdated++
			}
		}
	}

	// 3. .cursor/rules/personal-agent.mdc entrypoint.
	if _, err := os.Stat(personalRuleSrc); err == nil {
		ruleDest := filepath.Join(proj, ".cursor", "rules", "personal-agent.mdc")
		changed, issue := ensureProjectSymlink(proj, ruleDest, personalRuleSrc, "/.cursor/rules/personal-agent.mdc", isGit, checkOnly)
		if changed {
			summary.LinksUpdated++
		}
		if issue != "" {
			summary.Issues = append(summary.Issues, issue)
		}
	}

	// 4. Scan project managed dirs for broken symlinks.
	for _, dir := range []string{
		claudeSkills,
		codexSkills,
		cursorSkills,
		filepath.Join(proj, ".cursor", "rules"),
	} {
		summary.Issues = append(summary.Issues, findBrokenSymlinks(dir)...)
	}
}

func consolidateSkillsToAgentsDir(proj, claudeSkills, canonicalSkills string, isGit bool) error {
	if err := os.MkdirAll(filepath.Dir(canonicalSkills), 0o755); err != nil {
		return err
	}
	hasTracked := false
	if isGit {
		out, err := exec.Command("git", "-C", proj, "ls-files", ".claude/skills").Output()
		if err == nil && strings.TrimSpace(string(out)) != "" {
			hasTracked = true
		}
	}
	if hasTracked {
		cmd := exec.Command("git", "-C", proj, "mv", ".claude/skills", "agents/skills")
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git mv failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
	} else {
		if err := os.Rename(claudeSkills, canonicalSkills); err != nil {
			return err
		}
	}
	return os.Symlink(filepath.Join("..", "agents", "skills"), claudeSkills)
}

func ensureSkillsMirror(proj, srcPath, destPath, relExcl string, isGit, checkOnly bool) (changed int, issues []string) {
	fi, err := os.Lstat(destPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return 0, []string{fmt.Sprintf("stat %s: %v", destPath, err)}
		}
		relTarget, err := filepath.Rel(filepath.Dir(destPath), srcPath)
		if err != nil {
			return 0, []string{fmt.Sprintf("rel %s: %v", destPath, err)}
		}
		didChange, issue := ensureProjectSymlink(proj, destPath, relTarget, relExcl, isGit, checkOnly)
		if didChange {
			changed++
		}
		if issue != "" {
			issues = append(issues, issue)
		}
		return changed, issues
	}

	if fi.Mode()&os.ModeSymlink != 0 {
		// Symlink exists: verify it resolves to the same real dir as srcPath.
		a, errA := filepath.EvalSymlinks(srcPath)
		b, errB := filepath.EvalSymlinks(destPath)
		if errA != nil || errB != nil || a != b {
			relTarget, _ := filepath.Rel(filepath.Dir(destPath), srcPath)
			didChange, issue := ensureProjectSymlink(proj, destPath, relTarget, relExcl, isGit, checkOnly)
			if didChange {
				changed++
			}
			if issue != "" {
				issues = append(issues, issue)
			}
		} else if isGit && !checkOnly {
			_ = ensureGitExcludeIfUntracked(proj, destPath, relExcl)
		}
		return changed, issues
	}

	// destPath is a real directory (e.g. team repo already tracks both .claude/skills and .agents/skills):
	// ensure every skill subdir in srcPath is reachable inside destPath without overwriting existing entries.
	if !fi.IsDir() {
		return 0, []string{fmt.Sprintf("conflict (not dir/symlink): %s", destPath)}
	}
	entries, err := os.ReadDir(srcPath)
	if err != nil {
		return 0, nil
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		srcItem := filepath.Join(srcPath, entry.Name())
		st, err := os.Stat(srcItem)
		if err != nil || !st.IsDir() {
			continue
		}
		destItem := filepath.Join(destPath, entry.Name())
		if _, err := os.Lstat(destItem); err == nil {
			continue // already present (either tracked real dir or symlink)
		}
		relTarget, err := filepath.Rel(destPath, srcItem)
		if err != nil {
			continue
		}
		itemExcl := relExcl + "/" + entry.Name()
		didChange, issue := ensureProjectSymlink(proj, destItem, relTarget, itemExcl, isGit, checkOnly)
		if didChange {
			changed++
		}
		if issue != "" {
			issues = append(issues, issue)
		}
	}
	return changed, issues
}

func ensureProjectSymlink(proj, linkPath, wantTarget, relExclude string, isGit, checkOnly bool) (changed bool, issue string) {
	didChange, errMsg := ensureSymlink(linkPath, wantTarget, checkOnly)
	if errMsg != "" {
		return didChange, errMsg
	}
	if isGit && !checkOnly {
		_ = ensureGitExcludeIfUntracked(proj, linkPath, relExclude)
	}
	return didChange, ""
}

func ensureGitExcludeIfUntracked(proj, fullPath, excludePattern string) error {
	rel, err := filepath.Rel(proj, fullPath)
	if err != nil {
		return nil
	}
	slashed := filepath.ToSlash(rel)
	// If git tracks this path, do not add to exclude.
	if exec.Command("git", "-C", proj, "ls-files", "--error-unmatch", "--", slashed).Run() == nil {
		return nil
	}
	// If already ignored, nothing to do.
	if exec.Command("git", "-C", proj, "check-ignore", "-q", "--", slashed).Run() == nil {
		return nil
	}
	// Resolve actual git dir (supports linked worktrees too).
	out, err := exec.Command("git", "-C", proj, "rev-parse", "--git-path", "info/exclude").Output()
	if err != nil {
		return err
	}
	excludePath := strings.TrimSpace(string(out))
	if !filepath.IsAbs(excludePath) {
		excludePath = filepath.Join(proj, excludePath)
	}
	if err := os.MkdirAll(filepath.Dir(excludePath), 0o755); err != nil {
		return err
	}
	existing, _ := os.ReadFile(excludePath)
	for line := range strings.SplitSeq(string(existing), "\n") {
		if strings.TrimSpace(line) == excludePattern {
			return nil
		}
	}
	f, err := os.OpenFile(excludePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	prefix := ""
	if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
		prefix = "\n"
	}
	_, err = fmt.Fprintf(f, "%s%s\n", prefix, excludePattern)
	return err
}

func hasGitDir(proj string) bool {
	_, err := os.Stat(filepath.Join(proj, ".git"))
	return err == nil
}

func isPersonalProject(proj string, isGit bool) bool {
	if !isGit {
		return true
	}
	out, err := exec.Command("git", "-C", proj, "remote", "get-url", "origin").Output()
	if err != nil {
		return true // no-origin personal repo
	}
	origin := strings.ToLower(strings.TrimSpace(string(out)))
	return origin == "" || strings.Contains(origin, "sunagawasei/")
}

func isRealDir(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.IsDir() && fi.Mode()&os.ModeSymlink == 0
}

func isRealFile(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode().IsRegular()
}

func isSymlinkTo(p, wantTarget string) bool {
	fi, err := os.Lstat(p)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		return false
	}
	got, err := os.Readlink(p)
	return err == nil && got == wantTarget
}

func consolidateClaudeMDToAgentsMD(proj, claudeMD, agentsMD string, isGit bool) error {
	if isSymlinkTo(agentsMD, "CLAUDE.md") {
		if err := os.Remove(agentsMD); err != nil {
			return err
		}
	}
	if isGit && exec.Command("git", "-C", proj, "ls-files", "--error-unmatch", "--", "CLAUDE.md").Run() == nil {
		if out, err := exec.Command("git", "-C", proj, "mv", "CLAUDE.md", "AGENTS.md").CombinedOutput(); err != nil {
			return fmt.Errorf("git mv CLAUDE.md AGENTS.md: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	return os.Rename(claudeMD, agentsMD)
}

func pathExists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func firstExistingDir(paths ...string) string {
	for _, p := range paths {
		st, err := os.Stat(p)
		if err == nil && st.IsDir() {
			return p
		}
	}
	return ""
}
