package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type slimAllOptions struct {
	roots       []string
	stateDir    string
	agent       string
	model       string
	apply       bool
	concurrency int
	minLines    int
	runner      slimRunner
	now         func() time.Time
}

type slimRunner func(ctx context.Context, agent, model, path, content string) (string, error)

type discoveredFile struct {
	Path      string
	Lines     int
	Scope     string // personal_tracked, local_untracked, non_git
	SkipCause string // non-empty if excluded from slimming
}

type slimFileResult struct {
	Path        string `json:"path"`
	Scope       string `json:"scope,omitempty"`
	Status      string `json:"status"` // slimmed, would_slim, unchanged, skipped, error
	BeforeLines int    `json:"before_lines"`
	AfterLines  int    `json:"after_lines"`
	SavedLines  int    `json:"saved_lines"`
	BackupPath  string `json:"backup_path,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

type slimAllReport struct {
	Timestamp   string           `json:"timestamp"`
	Agent       string           `json:"agent"`
	Model       string           `json:"model,omitempty"`
	Apply       bool             `json:"apply"`
	Roots       []string         `json:"roots"`
	BackupDir   string           `json:"backup_dir,omitempty"`
	TotalBefore int              `json:"total_before_lines"`
	TotalAfter  int              `json:"total_after_lines"`
	TotalSaved  int              `json:"total_saved_lines"`
	Slimmed     int              `json:"slimmed_count"`
	Skipped     int              `json:"skipped_count"`
	Results     []slimFileResult `json:"results"`
}

var slimTargetNames = map[string]bool{
	"AGENTS.md":       true,
	"CLAUDE.md":       true,
	"CLAUDE.local.md": true,
}

var slimSkipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"attic":        true,
	"result":       true,
	".venv":        true,
	"venv":         true,
	"target":       true,
	"dist":         true,
	"build":        true,
	".next":        true,
	"vendor":       true,
	"db":           true,
	"worktrees":    true,
	"marketplaces": true,
	"fixtures":     true,
}

func runSlimAll(opts slimAllOptions) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if len(opts.roots) == 0 {
		opts.roots = []string{
			filepath.Join(home, ".config"),
			filepath.Join(home, "poc"),
			filepath.Join(home, "work"),
		}
	}
	if opts.stateDir == "" {
		opts.stateDir = filepath.Join(home, ".local", "state", "agent-audit")
	}
	if opts.concurrency <= 0 {
		opts.concurrency = 4
	}
	if opts.minLines <= 0 {
		opts.minLines = 15
	}
	if opts.now == nil {
		opts.now = time.Now
	}
	if opts.runner == nil {
		opts.runner = defaultSlimRunner
	}

	agent, err := resolveWeeklyAgent(opts.agent)
	if err != nil {
		return err
	}
	model := opts.model
	if model == "" && agent == "claude" {
		model = "sonnet"
	}

	files := discoverSlimTargets(opts.roots, opts.minLines)
	ts := opts.now().Format("2006-01-02-150405")
	backupDir := filepath.Join(opts.stateDir, "slim-backups", ts)

	report := slimAllReport{
		Timestamp: opts.now().UTC().Format(time.RFC3339),
		Agent:     agent,
		Model:     model,
		Apply:     opts.apply,
		Roots:     opts.roots,
	}
	if opts.apply {
		report.BackupDir = backupDir
	}

	active := make([]discoveredFile, 0, len(files))
	skippedResults := make([]slimFileResult, 0)
	for _, f := range files {
		if f.SkipCause != "" {
			report.Skipped++
			skippedResults = append(skippedResults, slimFileResult{
				Path:        f.Path,
				Scope:       f.Scope,
				Status:      "skipped",
				BeforeLines: f.Lines,
				AfterLines:  f.Lines,
				Reason:      f.SkipCause,
			})
			continue
		}
		active = append(active, f)
	}

	results := make([]slimFileResult, len(active))
	sem := make(chan struct{}, opts.concurrency)
	var wg sync.WaitGroup
	for i, f := range active {
		wg.Add(1)
		go func(idx int, df discoveredFile) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[idx] = processSlimFile(df, opts, agent, model, backupDir, home)
		}(i, f)
	}
	wg.Wait()

	allResults := append(results, skippedResults...)
	sort.Slice(allResults, func(i, j int) bool {
		if allResults[i].SavedLines != allResults[j].SavedLines {
			return allResults[i].SavedLines > allResults[j].SavedLines
		}
		return allResults[i].Path < allResults[j].Path
	})

	for _, r := range results {
		report.TotalBefore += r.BeforeLines
		report.TotalAfter += r.AfterLines
		report.TotalSaved += r.SavedLines
		if r.Status == "slimmed" || r.Status == "would_slim" {
			report.Slimmed++
		}
	}
	report.Results = allResults

	if err := os.MkdirAll(opts.stateDir, 0o700); err != nil {
		return err
	}
	reportPath := filepath.Join(opts.stateDir, fmt.Sprintf("slim-all-%s.json", ts))
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	if err := os.WriteFile(reportPath, encoded, 0o600); err != nil {
		return err
	}

	fmt.Printf("report=%s agent=%s model=%s apply=%t targets=%d slimmed=%d skipped=%d lines=%d->%d (saved %d)\n",
		reportPath, report.Agent, report.Model, report.Apply, len(active), report.Slimmed, report.Skipped,
		report.TotalBefore, report.TotalAfter, report.TotalSaved)
	for _, r := range results {
		short := strings.Replace(r.Path, home, "~", 1)
		if r.SavedLines > 0 {
			fmt.Printf("  %-10s %4d -> %4d (-%3d)  %s\n", r.Status, r.BeforeLines, r.AfterLines, r.SavedLines, short)
		} else if r.Status == "error" {
			fmt.Printf("  %-10s %4d            %s (%s)\n", r.Status, r.BeforeLines, short, r.Reason)
		}
	}
	if opts.apply && report.Slimmed > 0 {
		fmt.Printf("backups=%s\n", backupDir)
	}
	return nil
}

func processSlimFile(df discoveredFile, opts slimAllOptions, agent, model, backupDir, home string) slimFileResult {
	res := slimFileResult{
		Path:        df.Path,
		Scope:       df.Scope,
		BeforeLines: df.Lines,
		AfterLines:  df.Lines,
	}
	origBytes, err := os.ReadFile(df.Path)
	if err != nil {
		res.Status = "error"
		res.Reason = err.Error()
		return res
	}
	orig := string(origBytes)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	slimmed, err := opts.runner(ctx, agent, model, df.Path, orig)
	cancel()
	if err != nil {
		res.Status = "error"
		res.Reason = err.Error()
		return res
	}

	cleaned := normalizeSlimOutput(slimmed)
	if err := validateSlimOutput(orig, cleaned); err != nil {
		res.Status = "unchanged"
		res.Reason = err.Error()
		return res
	}

	afterLines := countLines(cleaned)
	if afterLines >= df.Lines {
		res.Status = "unchanged"
		res.Reason = "no line reduction"
		return res
	}
	res.AfterLines = afterLines
	res.SavedLines = df.Lines - afterLines

	if !opts.apply {
		res.Status = "would_slim"
		return res
	}

	relBackup := strings.TrimPrefix(strings.Replace(df.Path, home, "HOME", 1), string(os.PathSeparator))
	bPath := filepath.Join(backupDir, relBackup)
	if err := os.MkdirAll(filepath.Dir(bPath), 0o700); err != nil {
		res.Status = "error"
		res.Reason = fmt.Sprintf("mkdir backup: %v", err)
		return res
	}
	if err := os.WriteFile(bPath, origBytes, 0o600); err != nil {
		res.Status = "error"
		res.Reason = fmt.Sprintf("write backup: %v", err)
		return res
	}
	res.BackupPath = bPath

	st, err := os.Stat(df.Path)
	perm := os.FileMode(0o644)
	if err == nil {
		perm = st.Mode().Perm()
	}
	if err := os.WriteFile(df.Path, []byte(cleaned), perm); err != nil {
		res.Status = "error"
		res.Reason = fmt.Sprintf("write target: %v", err)
		return res
	}
	res.Status = "slimmed"
	return res
}

func discoverSlimTargets(roots []string, minLines int) []discoveredFile {
	var out []discoveredFile
	seen := map[string]bool{}
	repoMetaCache := map[string]repoMeta{}

	for _, root := range roots {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		if _, err := os.Stat(absRoot); err != nil {
			continue
		}
		_ = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(absRoot, path)
			depth := 0
			if rel != "." {
				depth = len(strings.Split(rel, string(os.PathSeparator)))
			}
			if d.IsDir() {
				name := d.Name()
				if slimSkipDirs[name] || strings.HasPrefix(name, ".trash") {
					return filepath.SkipDir
				}
				// Skip external skills / chatgpt project exports inside ~/.config
				slashed := filepath.ToSlash(rel)
				if strings.HasPrefix(slashed, "agents/skills") ||
					strings.HasPrefix(slashed, "codex/.chatgpt-projects") ||
					strings.HasPrefix(slashed, "claude/plugins") {
					return filepath.SkipDir
				}
				if depth > 4 {
					return filepath.SkipDir
				}
				return nil
			}
			if !slimTargetNames[d.Name()] {
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			if seen[path] {
				return nil
			}
			seen[path] = true

			raw, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			lines := countLines(string(raw))
			df := discoveredFile{Path: path, Lines: lines}

			if lines < minLines {
				df.SkipCause = fmt.Sprintf("too short (%d < %d lines)", lines, minLines)
				out = append(out, df)
				return nil
			}

			scope, skip := classifyFileScope(path, repoMetaCache)
			df.Scope = scope
			df.SkipCause = skip
			out = append(out, df)
			return nil
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

type repoMeta struct {
	topLevel string
	origin   string
	isGit    bool
}

func classifyFileScope(path string, cache map[string]repoMeta) (scope, skipCause string) {
	dir := filepath.Dir(path)
	meta, ok := cache[dir]
	if !ok {
		out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
		if err != nil {
			meta = repoMeta{isGit: false}
		} else {
			top := strings.TrimSpace(string(out))
			if resolvedTop, err := filepath.EvalSymlinks(top); err == nil {
				top = resolvedTop
			}
			originOut, _ := exec.Command("git", "-C", top, "remote", "get-url", "origin").Output()
			meta = repoMeta{
				topLevel: top,
				origin:   strings.TrimSpace(string(originOut)),
				isGit:    true,
			}
		}
		cache[dir] = meta
	}
	if !meta.isGit {
		return "non_git", ""
	}
	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		realPath = path
	}
	rel, err := filepath.Rel(meta.topLevel, realPath)
	if err != nil {
		return "local_untracked", ""
	}
	tracked := exec.Command("git", "-C", meta.topLevel, "ls-files", "--error-unmatch", "--", rel).Run() == nil
	if !tracked {
		return "local_untracked", ""
	}
	if isPersonalOrigin(meta.origin) {
		return "personal_tracked", ""
	}
	return "team_tracked", fmt.Sprintf("team/upstream tracked repo (%s)", meta.origin)
}

func isPersonalOrigin(origin string) bool {
	if origin == "" {
		return true
	}
	lower := strings.ToLower(origin)
	return strings.Contains(lower, "sunagawasei/")
}

func normalizeSlimOutput(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.Index(s, "\n"); idx >= 0 {
			rest := s[idx+1:]
			if trimmed, ok := strings.CutSuffix(rest, "```"); ok {
				s = strings.TrimSpace(trimmed)
			}
		}
	}
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return s
}

func validateSlimOutput(orig, slimmed string) error {
	if strings.TrimSpace(slimmed) == "" {
		return errors.New("empty slim output")
	}
	origLines := countLines(orig)
	newLines := countLines(slimmed)
	// Reject suspicious >75% truncation on non-trivial files.
	if origLines >= 30 && newLines*4 < origLines {
		return fmt.Errorf("rejected excessive shrinkage (%d -> %d lines)", origLines, newLines)
	}
	for _, mustKeep := range []string{"@AGENTS.md", prunableStartMarker, prunableEndMarker} {
		if strings.Contains(orig, mustKeep) && !strings.Contains(slimmed, mustKeep) {
			return fmt.Errorf("missing required directive/marker %q", mustKeep)
		}
	}
	return nil
}

func parseRoots(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	trimmed := strings.TrimSuffix(s, "\n")
	if trimmed == "" {
		return 0
	}
	return strings.Count(trimmed, "\n") + 1
}

const slimPromptTemplate = `あなたは AI コーディングエージェント向けの指示ファイル (CLAUDE.md / AGENTS.md) をスリム化する編集者です。

対象パス: %s

方針:
- **積極的に削る**:
  - コードやディレクトリを見れば分かる自明なファイル一覧・関数名・一般的なビルド/操作コマンドの羅列
  - グローバル規約や参照先ドキュメント (.claude/docs/ 等) と重複する説明、冗長な前置き・言い換え
  - モデルの標準的な能力だけで守れる自明な一般論
- **必ず残す**:
  - 非自明な罠・落とし穴 (破壊的操作、既存タイポ、特殊なブランチ名・更新手順、環境制約)
  - ユーザー固有の好み・判断基準・承認境界・安全規約・セキュリティ制約
  - 重要な参照先パス・@AGENTS.md・HTML コメントマーカー (<!-- ... -->)
- **出力ルール**:
  - スリム化後の Markdown 本文**のみ**をそのまま出力する (前置き・解説・変更点まとめ・外側のコードフェンスは一切付けない)
  - 元の言語 (日本語) と構造を保ち、簡潔な箇条書きに圧縮する
  - 既に十分簡潔で削る価値がなければ元の本文をそのまま返す

--- 元のファイル ---
%s
`

func defaultSlimRunner(ctx context.Context, agent, model, path, content string) (string, error) {
	dir, err := os.MkdirTemp("/tmp", "dotfiles-slim-all-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	prompt := fmt.Sprintf(slimPromptTemplate, path, content)

	var cli string
	var args []string
	switch agent {
	case "claude":
		cli = "claude"
		args = []string{
			"-p",
			"--setting-sources", "project",
			"--settings", `{"autoMemoryEnabled":false}`,
			"--strict-mcp-config", "--mcp-config", `{"mcpServers":{}}`,
			"--no-chrome", "--no-session-persistence",
			"--output-format", "text",
			"--tools", "",
		}
		if model != "" {
			args = append(args, "--model", model)
		}
	case "codex":
		cli = "codex"
		args = []string{
			"exec", "--ignore-user-config", "--ephemeral",
			"--skip-git-repo-check", "--sandbox", "read-only",
		}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-")
	case "cursor":
		cli = "cursor-agent"
		args = []string{"--print", "--mode", "ask", "--sandbox", "enabled", "--output-format", "text", "--trust"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, prompt)
	default:
		return "", fmt.Errorf("unsupported agent: %s", agent)
	}

	cmd := exec.CommandContext(ctx, cli, args...)
	cmd.Dir = dir
	if agent != "cursor" {
		cmd.Stdin = strings.NewReader(prompt)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s failed: %v (%s)", cli, err, truncateText(strings.TrimSpace(stderr.String()), 160))
	}
	return stdout.String(), nil
}
