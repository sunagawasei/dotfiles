package main

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFooterLines(t *testing.T) {
	b := board{Tasks: []task{{ID: "T1", Title: "a", Status: "done"}, {ID: "T2", Title: "b", Status: "implementing"}}}
	for i := range 6 {
		b.Tasks = append(b.Tasks, task{ID: string(rune('A' + i)), Title: "x", Status: "queued"})
	}
	got := strings.Join(footerLines(b), "\n")
	want := "8 tasks (1 done, 1 in progress, 6 open)\n✔ T1: a\n◼ T2: b\n◻ A: x\n◻ B: x\n◻ C: x\n◻ D: x\n… +2 pending"
	if got != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestFootersFollowTerminal(t *testing.T) {
	dir, err := os.MkdirTemp("", "tb")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	list := filepath.Join(dir, "list.json")
	if err := os.WriteFile(list, []byte(`{"tasks":[{"id":"T1","title":"a","status":"queued"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	h := herdr{socket: filepath.Join(dir, "s"), state: filepath.Join(dir, "state")}
	if err := os.MkdirAll(h.state, 0700); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string]binding{
		"moved": {Path: list, Owner: paneInfo{ID: "w1:p1", Terminal: "t1"}},
		"gone":  {Path: list, Owner: paneInfo{ID: "w2:p1", Terminal: "dead"}},
	} {
		if err := writeJSON(filepath.Join(h.state, name+".json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	listener, err := net.Listen("unix", h.socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		var req map[string]any
		_ = json.NewDecoder(conn).Decode(&req)
		// Pane IDs differ from the stored ones, and dead terminal's old ID is reused.
		_, _ = conn.Write([]byte(`{"result":{"panes":[{"pane_id":"w9:p1","terminal_id":"t1"},{"pane_id":"w2:p1","terminal_id":"new"}]}}` + "\n"))
	}()
	got, err := h.footers()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Terminal != "t1" {
		t.Fatalf("got %+v", got)
	}
	if h.bindingFile(paneInfo{ID: "w9:p1", Terminal: "t1"}) != filepath.Join(h.state, "moved.json") {
		t.Fatal("moved owner must keep its binding file")
	}
}
