// Command task-board-start keeps the task list current. As a UserPromptSubmit
// hook (Claude Code, Codex) and a sessionStart/postToolUse hook (Cursor Agent)
// it reads the list connected to the Herdr pane and says what is out of date.
// Outside Herdr, or when that cannot be read, it only asks for the first list.
// A rule in AGENTS.md alone was read but not followed, hence the hook.
package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ranBoard matches a shell command that creates or connects a task list, or a
// read of the skill file; either means the board has been handled.
var ranBoard = regexp.MustCompile(`task-board\s+(init|add|set|connect|attach)\b|task-board/SKILL\.md`)

const reminder = "作業の依頼なら、本作業に入る前に task-board スキルを呼び、タスク一覧を表示する(単発の作業でも省かない)。" +
	"質問や雑談だけで作業の依頼でなければ省略してよい。一度呼んだ後は再実行しない。"

// paneNote is added inside Herdr so the model connects the list to the pane
// instead of settling for a list in the conversation.
const paneNote = "Herdr 内の作業ペインは %q。会話内の一覧だけで済ませず、一覧を作ってこのペインへ接続し、表示を読み戻して確認する。"

const (
	unattached = "作業ペイン %q にタスク一覧が接続されていない。作業の依頼なら task-board スキルの手順で今回の一覧を接続し、表示を読み戻して確認する。"
	// keepOthers follows every message about a connected list.
	keepOthers = "今回の作業と一致する書き込み可能な一覧だけ更新し、別作業の一覧や閲覧専用の一覧は保持する。一覧: %s"
	emptyList  = "接続中のタスク一覧が空。今回の作業を登録する。"
	allDone    = "接続中のタスク一覧は全件完了している。後続の作業や割り込みがあれば、始める前に追加する。"
	noActive   = "接続中のタスク一覧に進行中の項目がない。着手する項目を implementing にし、一覧にない作業は追加する。"
	onlyWait   = "接続中のタスク一覧の未完了は待機中だけ。待ちが解けていれば状態を更新し、別の作業を進めるなら追加する。"
	stale      = "接続中のタスク一覧が15分以上更新されていない。状態を実態に合わせ、増えた作業を追加する。"
)

const (
	staleAfter    = 15 * time.Minute
	statusTimeout = 1500 * time.Millisecond
)

type hookInput struct {
	Event          string `json:"hook_event_name"`
	TranscriptPath string `json:"transcript_path"`
	Prompt         string `json:"prompt"`
	Conversation   string `json:"conversation_id"`
	Generation     string `json:"generation_id"`
}

type boardStatus struct {
	Attached  *bool  `json:"attached"`
	Path      string `json:"path"`
	Total     int    `json:"total"`
	Done      int    `json:"done"`
	Active    int    `json:"active"`
	Waiting   int    `json:"waiting"`
	Open      int    `json:"open"`
	UpdatedAt string `json:"updated_at"`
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

// readStatus fails on anything but a well-formed reply, so an error is never read as "no list".
func readStatus(pane string) (boardStatus, error) {
	ctx, cancel := context.WithTimeout(context.Background(), statusTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "task-board", "status", "--pane", pane, "--json")
	cmd.WaitDelay = 100 * time.Millisecond
	raw, err := cmd.Output()
	var st boardStatus
	if err == nil {
		err = json.Unmarshal(raw, &st)
	}
	if err == nil && st.Attached == nil {
		err = errors.New("unknown task-board status reply")
	}
	return st, err
}

func stateDir() (string, error) {
	dir := os.Getenv("TASK_BOARD_HOOK_STATE_DIR")
	if dir == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(cache, "task-board-start")
	}
	return dir, os.MkdirAll(dir, 0o700)
}

func stateFile(kind string, parts ...string) (string, error) {
	dir, err := stateDir()
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return filepath.Join(dir, fmt.Sprintf("%s-%x", kind, sum[:16])), err
}

// claimTurn lets one postToolUse call per generation through, even when calls run in parallel.
func claimTurn(h hookInput) bool {
	if h.Conversation == "" || h.Generation == "" {
		return false
	}
	file, err := stateFile("turn", h.Conversation, h.Generation)
	if err != nil {
		return false
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

// markerName is the only shape stateFile writes; nothing else in the directory is ours to delete.
var markerName = regexp.MustCompile(`^(turn|stale)-[0-9a-f]{32}$`)

// pruneTurns drops day-old markers so they do not pile up.
func pruneTurns() {
	dir, err := stateDir()
	if err != nil {
		return
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.Type().IsRegular() || !markerName.MatchString(e.Name()) {
			continue
		}
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// cooled reports whether the stale note for this list is due, and records that it was given.
func cooled(path string) bool {
	file, err := stateFile("stale", path)
	if err != nil {
		return false
	}
	if info, err := os.Stat(file); err == nil && time.Since(info.ModTime()) < staleAfter {
		return false
	}
	return os.WriteFile(file, []byte(path), 0o600) == nil
}

func advice(st boardStatus) string {
	switch {
	case st.Total == 0:
		return emptyList
	case st.Done == st.Total:
		return allDone
	case st.Active == 0 && st.Open > 0:
		return noActive
	case st.Active == 0 && st.Waiting > 0:
		return onlyWait
	}
	at, err := time.Parse(time.RFC3339Nano, st.UpdatedAt)
	if err == nil && st.Active > 0 && time.Since(at) >= staleAfter && cooled(st.Path) {
		return stale
	}
	return ""
}

// message returns what to tell the agent, or "" to stay silent.
func message(h hookInput) string {
	called := h.TranscriptPath != "" && skillCalled(h.TranscriptPath)
	pane := os.Getenv("HERDR_PANE_ID")
	if pane != "" {
		if st, err := readStatus(pane); err == nil {
			if !*st.Attached {
				if called {
					return fmt.Sprintf(unattached, pane)
				}
				return reminder + fmt.Sprintf(paneNote, pane)
			}
			if note := advice(st); note != "" {
				return note + fmt.Sprintf(keepOthers, st.Path)
			}
			return ""
		}
	}
	// Nothing was measured: Cursor hears the first-list note only when its session starts.
	if called || h.Event == "postToolUse" {
		return ""
	}
	if pane != "" {
		return reminder + fmt.Sprintf(paneNote, pane)
	}
	return reminder
}

func run(in io.Reader, out io.Writer) {
	var h hookInput
	if json.NewDecoder(in).Decode(&h) != nil {
		return
	}
	switch h.Event {
	case "UserPromptSubmit":
		// Slash commands (/clear, /model ...) are not work requests.
		if strings.HasPrefix(strings.TrimSpace(h.Prompt), "/") {
			return
		}
	case "sessionStart":
		pruneTurns()
	case "postToolUse":
		if os.Getenv("HERDR_PANE_ID") == "" || !claimTurn(h) {
			return
		}
	default:
		return
	}
	text := message(h)
	if text == "" {
		return
	}
	if h.Event != "UserPromptSubmit" {
		_ = json.NewEncoder(out).Encode(map[string]string{"additional_context": text})
		return
	}
	var o output
	o.HookSpecificOutput.HookEventName = h.Event
	o.HookSpecificOutput.AdditionalContext = text
	_ = json.NewEncoder(out).Encode(o)
}

func main() { run(os.Stdin, os.Stdout) }
