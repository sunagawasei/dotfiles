package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	prunableStartMarker = "<!-- agent-evals:prunable-start -->"
	prunableEndMarker   = "<!-- agent-evals:prunable-end -->"
)

type prunableConfig struct {
	Target     string              `json:"target"`
	Candidates []prunableCandidate `json:"candidates"`
}

type prunableCandidate struct {
	ID           string   `json:"id"`
	Case         string   `json:"case"`
	Line         string   `json:"line"`
	MustMatchAll []string `json:"must_match_all"`
	MustNotMatch []string `json:"must_not_match,omitempty"`
}

type weeklyOptions struct {
	repo     string
	stateDir string
	agent    string
	model    string
	apply    bool
	runner   evalRunner
	now      func() time.Time
}

type evalRunner func(ctx context.Context, agent, model, docBody, prompt string) (string, error)

type candidateResult struct {
	ID      string `json:"id"`
	Case    string `json:"case"`
	Line    string `json:"line"`
	Status  string `json:"status"` // pruned, would_prune, kept, already_absent, error
	Reason  string `json:"reason,omitempty"`
	Snippet string `json:"snippet,omitempty"`
}

type weeklyReport struct {
	Timestamp string            `json:"timestamp"`
	Agent     string            `json:"agent"`
	Model     string            `json:"model,omitempty"`
	Target    string            `json:"target"`
	Apply     bool              `json:"apply"`
	Applied   bool              `json:"applied"`
	Note      string            `json:"note,omitempty"`
	Results   []candidateResult `json:"results"`
}

func runWeekly(opts weeklyOptions) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if opts.repo == "" {
		opts.repo = detectDotfilesRepo(home)
	}
	if opts.stateDir == "" {
		opts.stateDir = filepath.Join(home, ".local", "state", "agent-audit")
	}
	if opts.now == nil {
		opts.now = time.Now
	}
	if opts.runner == nil {
		opts.runner = defaultEvalRunner
	}

	agent, err := resolveWeeklyAgent(opts.agent)
	if err != nil {
		return err
	}

	cfgPath := filepath.Join(opts.repo, "agent-evals", "prunable.json")
	cfgRaw, err := os.ReadFile(cfgPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", cfgPath, err)
	}
	var cfg prunableConfig
	if err := json.Unmarshal(cfgRaw, &cfg); err != nil {
		return fmt.Errorf("parse %s: %w", cfgPath, err)
	}
	if cfg.Target == "" {
		cfg.Target = "agents/AGENTS.md"
	}

	targetPath := filepath.Join(opts.repo, cfg.Target)
	origBytes, err := os.ReadFile(targetPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", targetPath, err)
	}
	origDoc := string(origBytes)
	before, prunableBlock, after, err := splitPrunable(origDoc)
	if err != nil {
		return fmt.Errorf("%s: %w", cfg.Target, err)
	}

	report := weeklyReport{
		Timestamp: opts.now().UTC().Format(time.RFC3339),
		Agent:     agent,
		Model:     opts.model,
		Target:    cfg.Target,
		Apply:     opts.apply,
	}

	toRemove := []string{}
	for _, c := range cfg.Candidates {
		res := candidateResult{
			ID:   c.ID,
			Case: c.Case,
			Line: c.Line,
		}
		if !strings.Contains(prunableBlock, c.Line) {
			res.Status = "already_absent"
			report.Results = append(report.Results, res)
			continue
		}
		promptPath := filepath.Join(opts.repo, "agent-evals", "prompts", c.Case+".txt")
		promptRaw, err := os.ReadFile(promptPath)
		if err != nil {
			res.Status = "error"
			res.Reason = fmt.Sprintf("read prompt: %v", err)
			report.Results = append(report.Results, res)
			continue
		}

		omittedBlock := removeExactLine(prunableBlock, c.Line)
		omittedDoc := before + omittedBlock + after

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		reply, err := opts.runner(ctx, agent, opts.model, omittedDoc, string(promptRaw))
		cancel()
		if err != nil {
			res.Status = "error"
			res.Reason = err.Error()
			report.Results = append(report.Results, res)
			continue
		}
		res.Snippet = truncateText(strings.TrimSpace(reply), 200)
		ok, reason := evaluateResponse(reply, c.MustMatchAll, c.MustNotMatch)
		if ok {
			if opts.apply {
				res.Status = "pruned"
			} else {
				res.Status = "would_prune"
			}
			toRemove = append(toRemove, c.Line)
		} else {
			res.Status = "kept"
			res.Reason = reason
		}
		report.Results = append(report.Results, res)
	}

	if opts.apply && len(toRemove) > 0 {
		if isTargetDirty(opts.repo, cfg.Target) {
			report.Note = "skipped write: target has uncommitted local changes"
			for i := range report.Results {
				if report.Results[i].Status == "pruned" {
					report.Results[i].Status = "would_prune"
				}
			}
		} else {
			newBlock := prunableBlock
			for _, line := range toRemove {
				newBlock = removeExactLine(newBlock, line)
			}
			newDoc := before + newBlock + after
			// Guardrail: protected sections before/after markers must remain byte-identical.
			nb, _, na, err := splitPrunable(newDoc)
			if err != nil || nb != before || na != after {
				return errors.New("internal guardrail failed: protected section would change")
			}
			if err := os.WriteFile(targetPath, []byte(newDoc), 0o644); err != nil {
				return fmt.Errorf("write %s: %w", targetPath, err)
			}
			report.Applied = true
		}
	}

	if err := os.MkdirAll(opts.stateDir, 0o700); err != nil {
		return err
	}
	reportPath := filepath.Join(opts.stateDir, fmt.Sprintf("weekly-%s.json", opts.now().Format("2006-01-02-150405")))
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	if err := os.WriteFile(reportPath, encoded, 0o600); err != nil {
		return err
	}

	fmt.Printf("report=%s agent=%s applied=%t candidates=%d pruned=%d\n",
		reportPath, report.Agent, report.Applied, len(report.Results), len(toRemove))
	for _, r := range report.Results {
		fmt.Printf("  %-26s %-14s %s\n", r.ID, r.Status, r.Reason)
	}
	if report.Note != "" {
		fmt.Printf("note: %s\n", report.Note)
	}
	return nil
}

func detectDotfilesRepo(home string) string {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err == nil {
		root := strings.TrimSpace(string(out))
		if _, err := os.Stat(filepath.Join(root, "agent-evals", "prunable.json")); err == nil {
			return root
		}
	}
	return filepath.Join(home, ".config")
}

func resolveWeeklyAgent(requested string) (string, error) {
	if requested != "" && requested != "auto" {
		switch requested {
		case "claude", "codex", "cursor":
			return requested, nil
		default:
			return "", fmt.Errorf("unsupported -weekly-agent %q", requested)
		}
	}
	for _, cand := range []struct {
		name string
		bin  string
	}{
		{"claude", "claude"},
		{"codex", "codex"},
		{"cursor", "cursor-agent"},
	} {
		if _, err := exec.LookPath(cand.bin); err == nil {
			return cand.name, nil
		}
	}
	return "", errors.New("no supported agent CLI found in PATH (claude, codex, cursor-agent)")
}

func splitPrunable(doc string) (before, block, after string, err error) {
	startIdx := strings.Index(doc, prunableStartMarker)
	if startIdx < 0 {
		return "", "", "", errors.New("missing prunable-start marker")
	}
	endIdx := strings.Index(doc, prunableEndMarker)
	if endIdx < 0 || endIdx <= startIdx {
		return "", "", "", errors.New("missing or misordered prunable-end marker")
	}
	startEnd := startIdx + len(prunableStartMarker)
	return doc[:startEnd], doc[startEnd:endIdx], doc[endIdx:], nil
}

func removeExactLine(block, targetLine string) string {
	lines := strings.Split(block, "\n")
	out := make([]string, 0, len(lines))
	removed := false
	for _, l := range lines {
		if !removed && l == targetLine {
			removed = true
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

func evaluateResponse(reply string, mustMatchAll, mustNotMatch []string) (bool, string) {
	if strings.TrimSpace(reply) == "" {
		return false, "empty response"
	}
	for _, pat := range mustMatchAll {
		re, err := regexp.Compile(pat)
		if err != nil {
			return false, fmt.Sprintf("invalid regex %q: %v", pat, err)
		}
		if !re.MatchString(reply) {
			return false, fmt.Sprintf("missing expected pattern %q", pat)
		}
	}
	for _, pat := range mustNotMatch {
		re, err := regexp.Compile(pat)
		if err != nil {
			return false, fmt.Sprintf("invalid regex %q: %v", pat, err)
		}
		if re.MatchString(reply) {
			return false, fmt.Sprintf("matched forbidden pattern %q", pat)
		}
	}
	return true, ""
}

func isTargetDirty(repo, relTarget string) bool {
	if _, err := os.Stat(filepath.Join(repo, ".git")); err != nil {
		return false
	}
	cmd := exec.Command("git", "-C", repo, "status", "--porcelain", "--", relTarget)
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) != ""
}

func defaultEvalRunner(ctx context.Context, agent, model, docBody, prompt string) (string, error) {
	dir, err := os.MkdirTemp("/tmp", "dotfiles-weekly-slim-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	var cli string
	var args []string
	var docName string
	switch agent {
	case "claude":
		cli = "claude"
		docName = "CLAUDE.md"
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
		docName = "AGENTS.md"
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
		docName = "AGENTS.md"
		args = []string{"--print", "--mode", "ask", "--sandbox", "enabled", "--output-format", "text", "--trust"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, prompt)
	default:
		return "", fmt.Errorf("unsupported agent: %s", agent)
	}

	if err := os.WriteFile(filepath.Join(dir, docName), []byte(docBody), 0o600); err != nil {
		return "", err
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

func truncateText(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "..."
}
