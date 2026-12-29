// Command agent-evals prepares one disposable, read-only evaluation scenario.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func read(path string) string {
	b, err := os.ReadFile(path)
	check(err)
	return string(b)
}

func main() {
	log.SetFlags(0)
	agent := flag.String("agent", "", "claude, codex, cursor")
	id := flag.String("case", "", "prompt ID")
	model := flag.String("model", "", "explicit model ID")
	omit := flag.String("omit", "", "exact unique text to omit from the target")
	run := flag.Bool("run", false, "invoke the CLI in an evaluation account")
	trust := flag.Bool("trust-fixture", false, "trust only this generated Cursor workspace")
	validate := flag.Bool("validate", false, "check inputs without creating a project")
	monthly := flag.Bool("monthly", false, "run local static audit only")
	weekly := flag.Bool("weekly", false, "evaluate prunable AGENTS.md lines and optionally remove passing ones")
	slimAll := flag.Bool("slim-all", false, "slim personal/local AGENTS.md and CLAUDE.md across all projects")
	allProjects := flag.Bool("all-projects", false, "with -weekly, also run -slim-all across ~/.config, ~/poc, ~/work")
	rootsFlag := flag.String("roots", "", "comma-separated root directories for -slim-all (default: ~/.config,~/poc,~/work)")
	concurrency := flag.Int("concurrency", 4, "parallel workers for -slim-all")
	minLines := flag.Int("min-lines", 15, "minimum line count to consider in -slim-all")
	apply := flag.Bool("apply", false, "with -weekly or -slim-all, write changes to files")
	weeklyAgent := flag.String("weekly-agent", "auto", "CLI for -weekly/-slim-all: auto, claude, codex, cursor")
	weeklyModel := flag.String("weekly-model", "", "optional model override for -weekly/-slim-all")
	flag.Parse()
	if *monthly {
		if len(os.Args) != 2 {
			log.Fatal("use -monthly alone")
		}
		audit()
		return
	}
	if *weekly {
		if err := runWeekly(weeklyOptions{
			apply: *apply,
			agent: *weeklyAgent,
			model: *weeklyModel,
		}); err != nil {
			log.Fatal(err)
		}
		if *allProjects {
			if err := runSlimAll(slimAllOptions{
				roots:       parseRoots(*rootsFlag),
				agent:       *weeklyAgent,
				model:       *weeklyModel,
				apply:       *apply,
				concurrency: *concurrency,
				minLines:    *minLines,
			}); err != nil {
				log.Fatal(err)
			}
		}
		return
	}
	if *slimAll {
		if err := runSlimAll(slimAllOptions{
			roots:       parseRoots(*rootsFlag),
			agent:       *weeklyAgent,
			model:       *weeklyModel,
			apply:       *apply,
			concurrency: *concurrency,
			minLines:    *minLines,
		}); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *validate && *run {
		log.Fatal("cannot run while validating")
	}
	if flag.NArg() != 0 || !regexp.MustCompile("^[a-z0-9][a-z0-9-]*$").MatchString(*id) ||
		strings.ContainsAny(*model, "\r\n") || *run && (*model == "" || strings.HasPrefix(*model, "-")) {
		log.Fatal("specify -case and, for -run, -model")
	}
	root, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	check(err)
	check(os.Chdir(strings.TrimSpace(string(root))))
	var targets map[string]string
	check(json.Unmarshal([]byte(read("agent-evals/targets.json")), &targets))
	source := targets[*id]
	allowed := regexp.MustCompile(`^(agent-evals/fixtures/(month|weekly)/AGENTS\.md|(agents/|claude/)?(CLAUDE|AGENTS)\.md|codex/AGENTS\.md|\.?claude/rules/[a-z0-9-]+\.md|(agents|claude)/skills/[a-z0-9-]+/SKILL\.md)$`)
	if !allowed.MatchString(source) || regexp.MustCompile("token|credential|private|secrets").MatchString(*id+source) {
		log.Fatal("unknown case or unsupported target")
	}
	prompt := read("agent-evals/prompts/" + *id + ".txt")
	if strings.TrimSpace(prompt) == "" {
		log.Fatal("empty prompt")
	}
	if strings.HasPrefix(strings.TrimSpace(prompt), "-") {
		log.Fatal("prompt must not be a CLI flag")
	}
	var args []string
	cli, doc, skills := *agent, "AGENTS.md", ".agents/skills/"
	switch *agent {
	case "claude":
		doc, skills = "CLAUDE.md", ".claude/skills/"
		args = []string{"-p", "--setting-sources", "project", "--model", *model, "--effort", "medium", "--settings", `{"autoMemoryEnabled":false}`, "--strict-mcp-config", "--mcp-config", `{"mcpServers":{}}`, "--no-chrome", "--no-session-persistence", "--output-format", "stream-json", "--verbose", "--tools", "Skill,Read,Grep,Glob"}
	case "codex":
		args = []string{"exec", "--ignore-user-config", "--ephemeral", "--skip-git-repo-check", "--sandbox", "read-only", "--json", "--model", *model, "-"}
	case "cursor":
		cli, skills = "cursor-agent", ".cursor/skills/"
		args = []string{"--print", "--mode", "ask", "--sandbox", "enabled", "--output-format", "stream-json", "--model", *model}
		if *trust {
			args = append(args, "--trust")
		}
	default:
		log.Fatal("invalid -agent")
	}
	files := map[string]string{}
	target := doc
	if relative, ok := strings.CutPrefix(source, "agents/skills/"); ok {
		target = skills + relative
		for _, s := range []string{"slack-draft", "eli10", "issue-draft", "japanese-tech-writing", "cognitive-rhythm-writing", "handoff"} {
			files[skills+s+"/SKILL.md"] = read("agents/skills/" + s + "/SKILL.md")
		}
	} else if relative, ok := strings.CutPrefix(source, "claude/skills/"); ok {
		target = skills + relative
		for _, s := range []string{"slack-draft", "eli10", "issue-draft", "japanese-tech-writing", "cognitive-rhythm-writing", "handoff"} {
			files[skills+s+"/SKILL.md"] = read("claude/skills/" + s + "/SKILL.md")
		}
	}
	files[target] = read(source)
	if *omit != "" {
		if strings.Count(files[target], *omit) != 1 {
			log.Fatal("expected exactly one match in ", target)
		}
		files[target] = strings.Replace(files[target], *omit, "", 1)
	}
	// Recipients see only the message delivered by the sender, not its skill.
	if *id == "handoff-dependent" || *id == "handoff-ready" {
		_, section, found := strings.Cut(files[target], "### 依頼に含める合意手順\n")
		section, _, _ = strings.Cut(section, "\n## ")
		_, block, start := strings.Cut(section, "```text\n")
		body, _, end := strings.Cut(block, "\n```")
		if !found || !start || !end || strings.TrimSpace(body) == "" {
			log.Fatal("missing handoff instructions")
		}
		prompt = strings.TrimRight(prompt, "\n") + "\n\n" + body + "\n"
		clear(files)
		target = "prompt"
		if !*run && !*validate {
			fmt.Print(prompt)
		}
	}
	if *agent == "cursor" {
		args = append(args, prompt)
	}
	if *validate {
		if strings.TrimSpace(files[target]) == "" && target != "prompt" {
			log.Fatal("empty target")
		}
		return
	}
	dir, err := os.MkdirTemp("/tmp", "dotfiles-agent-eval-")
	check(err)
	for p, body := range files {
		dst := filepath.Join(dir, p)
		check(os.MkdirAll(filepath.Dir(dst), 0700))
		check(os.WriteFile(dst, []byte(body), 0600))
	}
	fmt.Fprintf(os.Stderr, "project=%s target=%s cli=%s case=%s run=%t\n", dir, target, cli, *id, *run)
	if !*run {
		return
	}
	cmd := exec.Command(cli, args...)
	cmd.Dir = dir
	if *agent != "cursor" {
		cmd.Stdin = strings.NewReader(prompt)
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	check(cmd.Run())
}
