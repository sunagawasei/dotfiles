package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func transcript(t *testing.T, lines ...string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "t.jsonl")
	if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func call(t *testing.T, event, prompt, tp string) string {
	t.Helper()
	b, err := json.Marshal(map[string]string{"hook_event_name": event, "prompt": prompt, "transcript_path": tp})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	run(bytes.NewReader(b), &out)
	return out.String()
}

const (
	claudeCall = `{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","name":"Skill","input":{"skill":"task-board"}}]}}`
	codexCall  = `{"type":"response_item","payload":{"type":"function_call","name":"exec_command","arguments":"{\"cmd\":\"cat ~/.config/claude/skills/task-board/SKILL.md\"}"}}`
	bashCall   = `{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","name":"Bash","input":{"command":"task-board init --list .claude/tasks/x.json"}}]}}`
	bashOther  = `{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","name":"Bash","input":{"command":"grep -rn task-board ."}}]}}`
	echoOnly   = `{"type":"attachment","message":{"content":"スキル一覧: task-board: Show a task list"}}`
)

func TestReminder(t *testing.T) {
	t.Run("Herdr 内では作業ペイン ID を添える", func(t *testing.T) {
		t.Setenv("HERDR_PANE_ID", "w1:p9")
		if got := call(t, "UserPromptSubmit", "直して", ""); !strings.Contains(got, `作業ペインは \"w1:p9\"`) {
			t.Errorf("no pane note: %s", got)
		}
	})
	t.Run("Herdr 外ではペインの案内を付けない", func(t *testing.T) {
		t.Setenv("HERDR_PANE_ID", "")
		if got := call(t, "UserPromptSubmit", "直して", ""); strings.Contains(got, "作業ペイン") {
			t.Errorf("pane note outside Herdr: %s", got)
		}
	})
	t.Run("transcript が無ければ注入する", func(t *testing.T) {
		if got := call(t, "UserPromptSubmit", "直して", ""); !strings.Contains(got, "task-board スキルを呼び") {
			t.Errorf("no reminder: %s", got)
		}
	})
	t.Run("スキル一覧の言及だけでは呼出し済みとみなさない", func(t *testing.T) {
		if got := call(t, "UserPromptSubmit", "直して", transcript(t, echoOnly)); got == "" {
			t.Error("echo treated as call")
		}
	})
	t.Run("Claude の Skill 呼出し後は注入しない", func(t *testing.T) {
		if got := call(t, "UserPromptSubmit", "続けて", transcript(t, echoOnly, claudeCall)); got != "" {
			t.Errorf("injected after call: %s", got)
		}
	})
	t.Run("Codex の tool call 後は注入しない", func(t *testing.T) {
		if got := call(t, "UserPromptSubmit", "続けて", transcript(t, codexCall)); got != "" {
			t.Errorf("injected after call: %s", got)
		}
	})
	t.Run("Bash で一覧を作った後は注入しない", func(t *testing.T) {
		if got := call(t, "UserPromptSubmit", "続けて", transcript(t, bashCall)); got != "" {
			t.Errorf("injected after CLI: %s", got)
		}
	})
	t.Run("task-board を検索しただけでは注入し続ける", func(t *testing.T) {
		if got := call(t, "UserPromptSubmit", "続けて", transcript(t, bashOther)); got == "" {
			t.Error("grep treated as call")
		}
	})
	t.Run("他のスキルの呼出しでは注入し続ける", func(t *testing.T) {
		other := strings.Replace(claudeCall, "task-board", "wrapup", 1)
		if got := call(t, "UserPromptSubmit", "続けて", transcript(t, other)); got == "" {
			t.Error("other skill treated as call")
		}
	})
	t.Run("スラッシュコマンドと他イベントでは注入しない", func(t *testing.T) {
		if got := call(t, "UserPromptSubmit", "/clear", ""); got != "" {
			t.Errorf("slash: %s", got)
		}
		if got := call(t, "Stop", "x", ""); got != "" {
			t.Errorf("stop: %s", got)
		}
	})
}
