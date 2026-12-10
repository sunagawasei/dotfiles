// Command task-board-session-guard is a Claude Code hook that keeps
// .claude/tasks/*.json owned by one session. A list without "session" is
// shown on every session's task board in that project, so a stale list from an
// earlier task keeps appearing in unrelated sessions.
//
//   - PreToolUse Write: a new list must carry the current session's ID prefix;
//     overwriting an existing list only needs a non-empty "session" (lists owned
//     by another session stay writable without changing owner).
//   - PostToolUse Edit/MultiEdit: blocks when the edit left "session" empty.
//
// auto.*.json is written by the task-board mod itself and is skipped.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const shortLen = 8

type hookInput struct {
	SessionID     string `json:"session_id"`
	HookEventName string `json:"hook_event_name"`
	ToolName      string `json:"tool_name"`
	Cwd           string `json:"cwd"`
	ToolInput     struct {
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	} `json:"tool_input"`
}

// isTaskList reports whether p is a direct child .json of a .claude/tasks dir.
func isTaskList(p string) bool {
	dir := filepath.Dir(p)
	base := filepath.Base(p)
	return filepath.Base(dir) == "tasks" &&
		filepath.Base(filepath.Dir(dir)) == ".claude" &&
		strings.HasSuffix(base, ".json") &&
		!strings.HasPrefix(base, "auto.")
}

// sessionOf returns the "session" string, mirroring the mod's
// String(json.session ?? ”) and ok=false when the text is not a JSON object.
func sessionOf(text string) (string, bool) {
	var m map[string]any
	if json.Unmarshal([]byte(text), &m) != nil {
		return "", false
	}
	switch v := m["session"].(type) {
	case nil:
		return "", true
	case string:
		return v, true
	default:
		return fmt.Sprint(v), true
	}
}

func short(id string) string {
	if len(id) > shortLen {
		return id[:shortLen]
	}
	return id
}

func resolve(h hookInput) string {
	p := h.ToolInput.FilePath
	if p != "" && !filepath.IsAbs(p) {
		p = filepath.Join(h.Cwd, p)
	}
	return p
}

type preOut struct {
	HookSpecificOutput struct {
		HookEventName            string `json:"hookEventName"`
		PermissionDecision       string `json:"permissionDecision"`
		PermissionDecisionReason string `json:"permissionDecisionReason"`
	} `json:"hookSpecificOutput"`
}

type postOut struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

func hint(id string) string {
	return fmt.Sprintf(`一覧の先頭に "session": "session-%s" を入れる(現在のセッションIDの先頭8桁)。`, short(id))
}

func run(in io.Reader, out io.Writer) {
	var h hookInput
	if json.NewDecoder(in).Decode(&h) != nil {
		return
	}
	p := resolve(h)
	if p == "" || !isTaskList(p) {
		return
	}
	switch {
	case h.HookEventName == "PreToolUse" && h.ToolName == "Write":
		sess, ok := sessionOf(h.ToolInput.Content)
		if !ok {
			return
		}
		_, err := os.Stat(p)
		isNew := os.IsNotExist(err)
		var reason string
		switch {
		case isNew && h.SessionID != "" && !strings.Contains(sess, short(h.SessionID)):
			reason = "新規のタスク一覧には、現在のセッションの session が必要。session が無い・他セッションの値の一覧は、別セッションの帯に出続ける。" + hint(h.SessionID)
		case !isNew && sess == "":
			reason = "既存のタスク一覧から session を消さない。session が無いと全セッションの帯に出続ける。元の session を残すこと。"
		}
		if reason == "" {
			return
		}
		var o preOut
		o.HookSpecificOutput.HookEventName = "PreToolUse"
		o.HookSpecificOutput.PermissionDecision = "deny"
		o.HookSpecificOutput.PermissionDecisionReason = reason
		_ = json.NewEncoder(out).Encode(o)
	case h.HookEventName == "PostToolUse" && (h.ToolName == "Edit" || h.ToolName == "MultiEdit"):
		b, err := os.ReadFile(p)
		if err != nil {
			return
		}
		if sess, ok := sessionOf(string(b)); ok && sess == "" {
			_ = json.NewEncoder(out).Encode(postOut{Decision: "block", Reason: "編集後のタスク一覧に session が無い。全セッションの帯に出続けるので直す。" + hint(h.SessionID)})
		}
	}
}

func main() { run(os.Stdin, os.Stdout) }
