package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	t.Setenv("HERDR_PANE_ID", "")
	t.Run("Herdr 内では作業ペイン ID を添える", func(t *testing.T) {
		t.Setenv("HERDR_PANE_ID", "w1:p9")
		t.Setenv("PATH", t.TempDir()) // no task-board: the status cannot be read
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

// fakeStatus puts a task-board on PATH that prints reply, or fails when reply is empty.
func fakeStatus(t *testing.T, reply string) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\ncat <<'EOF'\n" + reply + "\nEOF\n"
	if reply == "" {
		script = "#!/bin/sh\nexit 1\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "task-board"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/bin:/usr/bin")
	t.Setenv("HERDR_PANE_ID", "w1:p9")
	t.Setenv("TASK_BOARD_HOOK_STATE_DIR", t.TempDir())
}

func attachedReply(total, done, active, waiting, open int, updated time.Time) string {
	return fmt.Sprintf(`{"attached":true,"path":"/x/.claude/tasks/a.json","total":%d,"done":%d,"active":%d,"waiting":%d,"open":%d,"updated_at":%q}`,
		total, done, active, waiting, open, updated.UTC().Format(time.RFC3339Nano))
}

func TestStates(t *testing.T) {
	now, old := time.Now(), time.Now().Add(-time.Hour)
	for _, c := range []struct{ name, reply, want string }{
		{"未接続", `{"attached":false}`, "タスク一覧を表示する"},
		{"0件", attachedReply(0, 0, 0, 0, 0, now), emptyList},
		{"全件完了", attachedReply(2, 2, 0, 0, 0, now), allDone},
		{"進行中なしで未着手あり", attachedReply(2, 0, 0, 1, 1, now), noActive},
		{"未完了が待機のみ", attachedReply(2, 1, 0, 1, 0, now), onlyWait},
		{"進行中で15分以上更新なし", attachedReply(1, 0, 1, 0, 0, old), stale},
		{"進行中で更新直後", attachedReply(1, 0, 1, 0, 0, now), ""},
		{"更新時刻が未来", attachedReply(1, 0, 1, 0, 0, now.Add(time.Hour)), ""},
		{"更新時刻が不正", `{"attached":true,"total":1,"active":1,"updated_at":"x"}`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			fakeStatus(t, c.reply)
			got := call(t, "UserPromptSubmit", "直して", "")
			if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
				t.Errorf("got %q", got)
			}
		})
	}
	t.Run("15分の間は更新なしの案内を繰り返さない", func(t *testing.T) {
		fakeStatus(t, attachedReply(1, 0, 1, 0, 0, old))
		call(t, "UserPromptSubmit", "a", "")
		if got := call(t, "UserPromptSubmit", "b", ""); got != "" {
			t.Errorf("repeated: %s", got)
		}
	})
	t.Run("接続済みはスキル呼出し後も案内する", func(t *testing.T) {
		fakeStatus(t, attachedReply(1, 1, 0, 0, 0, now))
		if got := call(t, "UserPromptSubmit", "a", transcript(t, claudeCall)); !strings.Contains(got, "閲覧専用の一覧は保持する") {
			t.Errorf("got %q", got)
		}
	})
	t.Run("実測に失敗したら初回案内だけ", func(t *testing.T) {
		fakeStatus(t, "")
		if got := call(t, "UserPromptSubmit", "a", ""); !strings.Contains(got, "タスク一覧を表示する") {
			t.Errorf("got %q", got)
		}
		if got := call(t, "UserPromptSubmit", "a", transcript(t, claudeCall)); got != "" {
			t.Errorf("after call: %s", got)
		}
	})
}

func cursorCall(t *testing.T, event, generation string) string {
	t.Helper()
	var out bytes.Buffer
	run(strings.NewReader(fmt.Sprintf(`{"hook_event_name":%q,"conversation_id":"c","generation_id":%q}`, event, generation)), &out)
	return out.String()
}

func TestCursor(t *testing.T) {
	fakeStatus(t, attachedReply(1, 1, 0, 0, 0, time.Now()))
	t.Run("sessionStart は additional_context を返す", func(t *testing.T) {
		if got := cursorCall(t, "sessionStart", ""); !strings.HasPrefix(got, `{"additional_context":`) {
			t.Errorf("got %q", got)
		}
	})
	t.Run("postToolUse は並列でも1ターン1回", func(t *testing.T) {
		results := make(chan string, 8)
		for range 8 {
			go func() {
				var out bytes.Buffer
				run(strings.NewReader(`{"hook_event_name":"postToolUse","conversation_id":"c","generation_id":"g1"}`), &out)
				results <- out.String()
			}()
		}
		said := 0
		for range 8 {
			if <-results != "" {
				said++
			}
		}
		if said != 1 {
			t.Errorf("said %d times", said)
		}
		if got := cursorCall(t, "postToolUse", "g2"); got == "" {
			t.Error("next turn is silent")
		}
	})
}

func TestPruneKeepsForeignFiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TASK_BOARD_HOOK_STATE_DIR", dir)
	marker := filepath.Join(dir, "turn-"+strings.Repeat("a", 32))
	foreign, empty := filepath.Join(dir, "notes.txt"), filepath.Join(dir, "keep")
	for _, p := range []string{marker, foreign} {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(empty, 0o700); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour)
	for _, p := range []string{marker, foreign, empty} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	pruneTurns()
	if _, err := os.Stat(marker); err == nil {
		t.Error("old marker remains")
	}
	for _, p := range []string{foreign, empty} {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}
}
