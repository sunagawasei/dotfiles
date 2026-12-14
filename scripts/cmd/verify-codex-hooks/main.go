// verify-codex-hooks checks $CODEX_HOME/hooks.json registers herdr-task-label on
// SessionStart and Stop, plus herdr-title on UserPromptSubmit.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sunagawasei/dotfiles/scripts/internal/reportoutput"
)

const (
	exitOK     = 0
	exitPolicy = 1
	exitInput  = 2

	herdrTaskLabelCmd = "~/.config/claude/hooks/herdr-task-label"
	herdrTitleCmd     = "~/.config/claude/hooks/herdr-title --workspace-only"
)

var requiredEvents = []string{"SessionStart", "Stop"}

type hooksDoc struct {
	Hooks map[string][]matcherGroup `json:"hooks"`
}

type matcherGroup struct {
	Matcher string    `json:"matcher"`
	Hooks   []hookCmd `json:"hooks"`
}

type hookCmd struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "verify-codex-hooks: ホームディレクトリの解決に失敗:", err)
		os.Exit(exitInput)
	}
	codexHome := os.Getenv("CODEX_HOME")
	if codexHome == "" {
		codexHome = filepath.Join(home, ".codex")
	}
	os.Exit(run(os.Stdout, filepath.Join(codexHome, "hooks.json"), home))
}

func run(writer io.Writer, hooksPath, home string) int {
	stdout := reportoutput.New(writer)
	data, err := os.ReadFile(hooksPath)
	if err != nil {
		stdout.Printf("ng: %s を読めない: %v\n", hooksPath, err)
		stdout.Println("  次の操作: cd scripts && go run ./cmd/install-codex-hooks")
		return exitInput
	}
	var doc hooksDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		stdout.Printf("ng: hooks.json のparseに失敗: %v\n", err)
		return exitInput
	}
	ng := 0
	for _, ev := range requiredEvents {
		if !eventHasCommand(doc.Hooks[ev], herdrTaskLabelCmd, false) {
			stdout.Printf("ng: hooks.%s に command %q が無い\n", ev, herdrTaskLabelCmd)
			stdout.Printf("  次の操作: cd scripts && go run ./cmd/install-codex-hooks\n")
			ng++
			continue
		}
		if ev == "SessionStart" && !eventHasCommand(doc.Hooks[ev], herdrTaskLabelCmd, true) {
			stdout.Println("ng: hooks.SessionStart に matcher が空の herdr-task-label が無い")
			stdout.Printf("  次の操作: cd scripts && go run ./cmd/install-codex-hooks\n")
			ng++
		}
	}
	if eventHasCommand(doc.Hooks["SessionEnd"], herdrTaskLabelCmd, false) {
		stdout.Println("ng: hooks.SessionEnd に herdr-task-label が載っている ($dir 再報告は Stop のみ)")
		ng++
	}
	if !eventHasCommand(doc.Hooks["UserPromptSubmit"], herdrTitleCmd, true) {
		stdout.Printf("ng: hooks.UserPromptSubmit に command %q が無い\n", herdrTitleCmd)
		stdout.Println("  次の操作: cd scripts && go run ./cmd/install-codex-hooks")
		ng++
	}
	for _, name := range []string{"herdr-task-label", "herdr-title"} {
		bin := filepath.Join(home, ".config", "claude", "hooks", name)
		if st, err := os.Stat(bin); err != nil || !st.Mode().IsRegular() || st.Mode()&0o111 == 0 {
			stdout.Printf("ng: %s が無いか実行不可\n", bin)
			stdout.Println("  次の操作: cd claude/hooks && go build -o . ./...")
			ng++
		}
	}
	if ng > 0 {
		return exitPolicy
	}
	stdout.Println("ok: Codex user hooks — SessionStart/Stop → herdr-task-label, UserPromptSubmit → herdr-title")
	stdout.Println("注意: Herdr の spaces $dir は HERDR_WORKSPACE_ID が付いたペイン内の Codex でのみ更新されます。")
	stdout.Println("注意: features.hooks を有効にし、/hooks で user 層のコマンドを信頼してください。")
	if stdout.Err() != nil {
		return exitInput
	}
	return exitOK
}

func eventHasCommand(groups []matcherGroup, command string, requireEmptyMatcher bool) bool {
	for _, g := range groups {
		if requireEmptyMatcher && g.Matcher != "" {
			continue
		}
		for _, h := range g.Hooks {
			if h.Type == "command" && strings.TrimSpace(h.Command) == command {
				return true
			}
		}
	}
	return false
}
