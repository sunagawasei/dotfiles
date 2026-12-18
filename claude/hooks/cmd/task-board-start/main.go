// Command task-board-start is a UserPromptSubmit hook for Claude Code and
// Codex. Until the session has run the task-board skill, every prompt gets a
// short instruction to run it before starting work. A rule in AGENTS.md alone
// was read but not followed, so the hook re-states it deterministically.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// ranBoard matches a shell command that creates or connects a task list, or a
// read of the skill file; either means the board has been handled.
var ranBoard = regexp.MustCompile(`task-board\s+(init|add|set|connect|attach)\b|task-board/SKILL\.md`)

const reminder = "作業の依頼なら、本作業に入る前に task-board スキルを呼び、タスク一覧を表示する(単発の作業でも省かない)。" +
	"質問や雑談だけで作業の依頼でなければ省略してよい。一度呼んだ後は再実行しない。"

// paneNote is added inside Herdr so the model connects the list to the pane
// instead of settling for a list in the conversation.
const paneNote = "Herdr 内の作業ペインは %q。会話内の一覧だけで済ませず、一覧を作ってこのペインへ接続し、表示を読み戻して確認する。"

type hookInput struct {
	Event          string `json:"hook_event_name"`
	TranscriptPath string `json:"transcript_path"`
	Prompt         string `json:"prompt"`
}

type output struct {
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
	} `json:"hookSpecificOutput"`
}

// skillCalled reports whether the transcript holds a tool call that runs the
// task-board skill: a Claude Code Skill tool_use, or a shell call that reads
// SKILL.md or runs the task-board CLI (Codex has no Skill tool).
func skillCalled(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 && lineCallsSkill(line) {
			return true
		}
		if err != nil {
			return false
		}
	}
}

func lineCallsSkill(line []byte) bool {
	if !strings.Contains(string(line), "task-board") {
		return false
	}
	var d struct {
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
		Payload struct {
			Type      string          `json:"type"`
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
			Input     json.RawMessage `json:"input"`
			Action    json.RawMessage `json:"action"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &d) != nil {
		return false
	}
	var blocks []struct {
		Type  string `json:"type"`
		Name  string `json:"name"`
		Input struct {
			Skill   string `json:"skill"`
			Command string `json:"command"`
		} `json:"input"`
	}
	if json.Unmarshal(d.Message.Content, &blocks) == nil {
		for _, b := range blocks {
			if b.Type == "tool_use" && b.Name == "Skill" && strings.HasSuffix(b.Input.Skill, "task-board") {
				return true
			}
			if b.Type == "tool_use" && b.Name == "Bash" && ranBoard.MatchString(b.Input.Command) {
				return true
			}
		}
	}
	switch d.Payload.Type {
	case "function_call", "local_shell_call", "custom_tool_call":
		for _, raw := range []json.RawMessage{d.Payload.Arguments, d.Payload.Input, d.Payload.Action} {
			if ranBoard.MatchString(string(raw)) {
				return true
			}
		}
	}
	return false
}

func run(in io.Reader, out io.Writer) {
	var h hookInput
	if json.NewDecoder(in).Decode(&h) != nil || h.Event != "UserPromptSubmit" {
		return
	}
	// Slash commands (/clear, /model ...) are not work requests.
	if strings.HasPrefix(strings.TrimSpace(h.Prompt), "/") {
		return
	}
	if h.TranscriptPath != "" && skillCalled(h.TranscriptPath) {
		return
	}
	var o output
	o.HookSpecificOutput.HookEventName = "UserPromptSubmit"
	o.HookSpecificOutput.AdditionalContext = reminder
	if pane := os.Getenv("HERDR_PANE_ID"); pane != "" {
		o.HookSpecificOutput.AdditionalContext += fmt.Sprintf(paneNote, pane)
	}
	_ = json.NewEncoder(out).Encode(o)
}

func main() { run(os.Stdin, os.Stdout) }
