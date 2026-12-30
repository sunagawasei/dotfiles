package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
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
