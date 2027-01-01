package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/bubbles/textarea"
)

func TestSplit(t *testing.T) {
	sample, rest := split("<sample>hi\nthere</sample>\nやあ", "sample")
	if sample != "hi\nthere" || rest != "やあ" {
		t.Fatalf("got %q / %q", sample, rest)
	}
	if sample, rest = split("</sample>壊れ<sample>", "sample"); sample != "" || rest != "</sample>壊れ<sample>" {
		t.Fatalf("got %q / %q", sample, rest)
	}
}

func TestMessages(t *testing.T) {
	tests := map[string]string{
		"claude": `{"type":"user","message":{"content":"直して"}}
{"type":"user","isMeta":true,"message":{"content":"meta"}}
{"type":"user","message":{"content":[{"type":"tool_result","content":"秘密"}]}}
{"type":"assistant","message":{"content":[{"type":"tool_use","input":{}},{"type":"text","text":"直した"}]}}`,
		"codex": `{"type":"response_item","payload":{"type":"message","role":"developer","content":[{"type":"input_text","text":"規約"}]}}
{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"直して"}]}}
{"type":"response_item","payload":{"type":"function_call_output","output":"秘密"}}
{"type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"直した"}]}}`,
		"cursor": `{"role":"user","message":{"content":[{"type":"text","text":"直して"}]}}
{"role":"assistant","message":{"content":[{"type":"text","text":"直した"},{"type":"tool_use"}]}}`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "s.jsonl")
			if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			want := []string{"user: 直して", "assistant: 直した"}
			if got := messages(p); !slices.Equal(got, want) {
				t.Fatalf("got %q", got)
			}
		})
	}
}

func TestJobPoll(t *testing.T) {
	dir := t.TempDir()
	j := job{ID: "1", Started: time.Now()}
	if _, ok := j.poll(dir); ok {
		t.Fatal("回答前に完了した")
	}
	if err := writeJSON(j.path(dir, ".result"), result{Text: "ok"}); err != nil {
		t.Fatal(err)
	}
	if r, ok := j.poll(dir); !ok || r.Text != "ok" {
		t.Fatalf("got %+v %v", r, ok)
	}
	j.Started = time.Now().Add(-time.Hour)
	if r, ok := j.poll(dir); !ok || r.Error == "" {
		t.Fatalf("期限切れを検出しない: %+v %v", r, ok)
	}
}

func TestMarkdown(t *testing.T) {
	const in = "**直前の `that bug` のこと**"
	if got := plain(in); got != "直前の that bug のこと" {
		t.Fatalf("got %q", got)
	}
	if got := inline(in); strings.ContainsAny(got, "*`") || !strings.Contains(got, "that bug") {
		t.Fatalf("got %q", got)
	}
}

func TestInputRows(t *testing.T) {
	tests := []struct {
		value string
		want  int
	}{
		{"", 1}, {"a", 1}, {"a\nb", 2}, {"a\n", 2},
		{strings.Repeat("a", 30), 2}, {strings.Repeat("\n", 30), maxInputRows},
	}
	for _, tt := range tests {
		if got := inputRows(tt.value, 20); got != tt.want {
			t.Errorf("%q: got %d, want %d", tt.value, got, tt.want)
		}
	}
}

func TestReset(t *testing.T) {
	m := model{in: textarea.New(), st: state{
		Sample: "hi", Copying: true, Pending: &job{},
		History: []entry{{"me", "古い質問"}},
	}}
	m.in.SetValue("書きかけ")
	m.reset([]string{"user: 直して", "assistant: 直した"})
	if m.st.Sample != "" || m.st.Copying || m.st.Pending != nil || m.in.Value() != "" {
		t.Fatalf("残っている: %+v %q", m.st, m.in.Value())
	}
	if want := []entry{{"agent", "直した"}}; !slices.Equal(m.st.History, want) {
		t.Fatalf("got %+v", m.st.History)
	}
}

func TestModeSwitchKeepsInput(t *testing.T) {
	m := model{dir: t.TempDir(), in: textarea.New(), st: state{Sample: "hi"}}
	m.in.Focus()
	m.in.SetValue("書きかけ")
	for _, want := range []struct{ writing, copying bool }{{false, true}, {true, false}, {false, false}} {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlQ})
		m = next.(model)
		if m.st.Writing != want.writing || m.st.Copying != want.copying || m.in.Value() != "書きかけ" {
			t.Fatalf("writing=%v copying=%v input=%q", m.st.Writing, m.st.Copying, m.in.Value())
		}
	}
	m.receive("request_or_question", result{Text: "<sample>new one</sample>"})
	if m.in.Value() != "書きかけ" || !m.st.Copying {
		t.Fatalf("回答で消えた: %q", m.in.Value())
	}
}

func TestDeleteLine(t *testing.T) {
	m := model{in: textarea.New()}
	m.in.Focus()
	m.in.SetValue("a\nb\nc")
	m.in.CursorUp()
	m.deleteLine()
	if m.in.Value() != "a\nc" || m.in.Line() != 1 {
		t.Fatalf("got %q line %d", m.in.Value(), m.in.Line())
	}
	m.deleteLine()
	m.deleteLine()
	m.deleteLine()
	if m.in.Value() != "" {
		t.Fatalf("got %q", m.in.Value())
	}
}

func TestCoachChatKeepsAllRequests(t *testing.T) {
	h := []entry{{"agent", "返信"}, {"me", "最初の依頼"}, {"coach", "古い返答"}}
	for range 10 {
		h = append(h, entry{"me", "依頼"}, entry{"coach", "返答"})
	}
	got := coachChat(h)
	if !strings.Contains(got, "me: 最初の依頼") || strings.Contains(got, "古い返答") || strings.Contains(got, "返信") {
		t.Fatalf("got %s", got)
	}
}

func TestParseAnswer(t *testing.T) {
	const init = `{"type":"system","subtype":"init","model":"Gemini"}` + "\n"
	const blocked = `{"type":"tool_call","subtype":"completed","tool_call":{"readToolCall":{"result":{"error":{}}}}}` + "\n"
	const ran = `{"type":"tool_call","subtype":"completed","tool_call":{"grepToolCall":{"result":{"success":{}}}}}` + "\n"
	const done = `{"type":"result","is_error":false,"result":"ok\n"}` + "\n"
	r, err := parseAnswer([]byte(init + blocked + done))
	if err != nil || r.Text != "ok" || r.Model != "Gemini" {
		t.Fatalf("got %+v %v", r, err)
	}
	for _, out := range []string{init + ran + done, "ActionRequiredError: usage limit", `{"type":"result","is_error":true,"result":"失敗"}`} {
		if _, err := parseAnswer([]byte(out)); err == nil {
			t.Fatalf("エラーにならない: %s", out)
		}
	}
}
func TestStash(t *testing.T) {
	m := model{in: textarea.New()}
	m.in.SetValue("長い質問")
	m.stash()
	if m.in.Value() != "" || m.st.Stash != "長い質問" {
		t.Fatalf("退避できていない: %q %q", m.in.Value(), m.st.Stash)
	}
	m.in.SetValue("割り込み")
	m.stash()
	if m.in.Value() != "長い質問" || m.st.Stash != "割り込み" {
		t.Fatalf("入れ替わらない: %q %q", m.in.Value(), m.st.Stash)
	}
}

func TestSend(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "args")
	bin := filepath.Join(dir, "herdr")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf '%s|' \"$@\" > \""+log+"\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HERDR_BIN_PATH", bin)
	tests := map[string]struct {
		run  bool
		want string
	}{
		"入力欄に入れるだけ": {false, "pane|send-text|w1:p1|\x1b[200~a\nb\x1b[201~|"},
		"送信して実行":    {true, "agent|prompt|w1:p1|a\nb|"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			model{dir: dir, t: target{pane: "w1:p1"}, in: textarea.New()}.send("a\nb", tt.run)
			got, err := os.ReadFile(log)
			if err != nil || string(got) != tt.want {
				t.Fatalf("got %q %v", got, err)
			}
		})
	}
}

func TestResetNeedsTwoPresses(t *testing.T) {
	var m tea.Model = model{dir: t.TempDir(), in: textarea.New(), st: state{Sample: "keep"}}
	key := tea.KeyMsg{Type: tea.KeyCtrlN}
	m, _ = m.Update(key)
	if got := m.(model).st.Sample; got != "keep" {
		t.Fatalf("1 回目で消えた: %q", got)
	}
	m, _ = m.Update(key)
	if got := m.(model).st.Sample; got != "" {
		t.Fatalf("2 回目で消えない: %q", got)
	}
}

func TestIntentHidesSampleWithoutLosingIt(t *testing.T) {
	m := model{dir: t.TempDir(), in: textarea.New(), st: state{Sample: "keep", Writing: true}}
	m.in.Focus()
	m.in.SetValue("日本語の文")
	next, _ := m.enter()
	m = next.(model)
	if got := m.st.sample(); got != "" {
		t.Fatalf("英作文中に前の見本が出る: %q", got)
	}
	m.cycleMode() // 英作文 → 質問
	m.cycleMode() // 質問 → 写す
	if m.st.mode() != modeCopy || m.st.sample() != "keep" {
		t.Fatalf("写本に戻れない: mode=%d sample=%q", m.st.mode(), m.st.sample())
	}
}

func TestCopyModeWithoutSample(t *testing.T) {
	m := model{in: textarea.New()}
	m.cycleMode()
	if m.st.mode() != modeCopy {
		t.Fatalf("写本に入れない: mode=%d", m.st.mode())
	}
}
