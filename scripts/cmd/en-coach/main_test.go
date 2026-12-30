package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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

func TestSetModeKeepsDrafts(t *testing.T) {
	m := model{in: textarea.New()}
	m.in.SetValue("質問の書きかけ")
	for _, step := range []struct {
		copying      bool
		before, want string
	}{
		{true, "", ""},
		{false, "写本の書きかけ", "質問の書きかけ"},
		{true, "", "写本の書きかけ"},
	} {
		if step.before != "" {
			m.in.SetValue(step.before)
		}
		m.setMode(step.copying)
		if got := m.in.Value(); got != step.want {
			t.Fatalf("got %q, want %q", got, step.want)
		}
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
	m.setMode(true)
	m.stash()
	if m.in.Value() != "" {
		t.Fatalf("別のモードの退避が戻った: %q", m.in.Value())
	}
	m.setMode(false)
	m.in.SetValue("割り込み")
	m.stash()
	if m.in.Value() != "長い質問" || m.st.Stash != "割り込み" {
		t.Fatalf("入れ替わらない: %q %q", m.in.Value(), m.st.Stash)
	}
}
