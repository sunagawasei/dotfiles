package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newList(t *testing.T, body string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".claude", "tasks")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "list.json")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

const sample = `{"task_board_shared":true,"updated_at":"2026-01-01T00:00:00Z","note":"keep","tasks":[
{"id":"T1","title":"a","status":"done","completed_at":"2026-01-01T00:00:00Z","x":1},
{"id":"T2","title":"b","status":"waiting (承認(本人)待ち)"},
{"id":"T3","title":"c","status":"queued"}]}`

func TestStatusNote(t *testing.T) {
	for status, want := range map[string]string{
		"waiting":            "",
		"waiting (承認(本人)待ち)": "承認(本人)待ち",
		"waiting（査読待ち）":      "査読待ち",
		"waiting: CI":        "CI",
		"waiting (a) と (b)":  "(a) と (b)",
	} {
		if got := statusNote(status); got != want {
			t.Errorf("%q: got %q want %q", status, got, want)
		}
	}
}

func TestEditRemoveMove(t *testing.T) {
	path := newList(t, sample)
	if err := run([]string{"edit", "--list", path, "T1", "renamed"}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"remove", "--list", path, "T3"}); err != nil {
		t.Fatal(err)
	}
	b, err := loadBoard(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Tasks) != 2 || b.Tasks[0].Title != "renamed" || string(b.Tasks[0].fields["x"]) != "1" || b.Tasks[0].CompletedAt.IsZero() {
		t.Fatalf("%+v", b.Tasks)
	}
	if err := run([]string{"move", "--list", path, "T1", "up"}); err == nil {
		t.Fatal("done task moved")
	}
}

func TestMoveStaysInGroup(t *testing.T) {
	b := board{Tasks: []task{{ID: "W1", Status: "waiting"}, {ID: "O1", Status: "queued"}, {ID: "W2", Status: "waiting"}}}
	if _, err := b.moveTask("W2", -1); err != nil {
		t.Fatal(err)
	}
	if got := b.Tasks[0].ID + b.Tasks[1].ID + b.Tasks[2].ID; got != "W2O1W1" {
		t.Fatal(got)
	}
}

func TestSync(t *testing.T) {
	path := newList(t, sample)
	var out bytes.Buffer
	if err := listTasks(&out, path, true); err != nil {
		t.Fatal(err)
	}
	var listed struct{ Revision string }
	if err := json.Unmarshal(out.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(t.TempDir(), "in.json")
	write := func(body string) {
		if err := os.WriteFile(input, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	before := read(t, path)
	write(out.String())
	if err := syncList(path, listed.Revision, input, false); err != nil || read(t, path) != before {
		t.Fatal("unchanged input must not rewrite the list", err)
	}
	write(`[]`)
	if err := syncList(path, listed.Revision, input, false); err == nil || read(t, path) != before {
		t.Fatal("empty sync must need --allow-empty")
	}
	write(`[{"id":"T1","title":"a2"},{"id":"N","title":"new","status":"done"}]`)
	if err := syncList(path, "stale", input, false); err == nil || read(t, path) != before {
		t.Fatal("stale revision must not write")
	}
	if err := syncList(path, listed.Revision, input, false); err != nil {
		t.Fatal(err)
	}
	b, err := loadBoard(path)
	if err != nil {
		t.Fatal(err)
	}
	first := b.Tasks[0]
	if len(b.Tasks) != 2 || first.Title != "a2" || first.Status != "done" || string(first.fields["x"]) != "1" ||
		stringField(first.fields, "completed_at") != "2026-01-01T00:00:00Z" || b.Tasks[1].CompletedAt.IsZero() ||
		stringField(b.fields, "note") != "keep" {
		t.Fatalf("%s", read(t, path))
	}
	write(`[]`)
	if err := syncList(path, b.revision, input, true); err != nil {
		t.Fatal(err)
	}
}

func TestEditCommandsRejectPrivateLists(t *testing.T) {
	path := newList(t, `{"session":"s","tasks":[{"id":"T1","title":"a","status":"queued"}]}`)
	for _, args := range [][]string{{"edit", "--list", path, "T1", "b"}, {"remove", "--list", path, "T1"}, {"list", "--list", path}} {
		if err := run(args); err == nil {
			t.Error(args[0], "accepted a private list")
		}
	}
}

func TestFooterWaiting(t *testing.T) {
	b := board{Tasks: []task{{ID: "T0", Title: "a", Status: "implementing"}}}
	for _, id := range []string{"A", "B", "C", "D", "E"} {
		b.Tasks = append(b.Tasks, task{ID: id, Title: "x", Status: "waiting (承認待ち)"})
	}
	b.Tasks = append(b.Tasks, task{ID: "O", Title: "y", Status: "queued"}, task{ID: "P", Title: "z", Status: "queued"})
	want := "8 tasks (0 done, 1 in progress, 5 waiting, 2 open)\n◼ T0: a\n◷ A: x (承認待ち)\n◷ B: x (承認待ち)\n◷ C: x (承認待ち)\n◻ O: y\n… +3 pending"
	if got := strings.Join(footerLines(b), "\n"); got != want {
		t.Fatalf("got:\n%s", got)
	}
	if got := taskRow(b.Tasks[1], 80, false); !strings.Contains(got, yellow+"◷ A: x (承認待ち)") {
		t.Fatalf("row: %q", got)
	}
}

// fakeSocket answers every pane.get with reply.
func fakeSocket(t *testing.T, reply string) herdr {
	t.Helper()
	dir, err := os.MkdirTemp("", "tb")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	h := herdr{socket: filepath.Join(dir, "s"), state: filepath.Join(dir, "state")}
	listener, err := net.Listen("unix", h.socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			var req map[string]any
			_ = json.NewDecoder(conn).Decode(&req)
			_, _ = conn.Write([]byte(reply + "\n"))
			_ = conn.Close()
		}
	}()
	return h
}

func TestStatusSeparatesUnattachedFromFailures(t *testing.T) {
	h := fakeSocket(t, `{"result":{"pane":{"pane_id":"w1:p1","terminal_id":"t1"}}}`)
	if _, err := h.status("w1:p1"); !errors.Is(err, errNotAttached) {
		t.Fatal("no state directory:", err)
	}
	if err := os.MkdirAll(h.state, 0700); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(h.state, "bad.json")
	if err := os.WriteFile(bad, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := h.status("w1:p1"); err == nil || errors.Is(err, errNotAttached) {
		t.Fatal("broken binding:", err)
	}
	for name, b := range map[string]binding{
		"no path":  {Owner: paneInfo{ID: "w1:p1", Terminal: "t1"}},
		"no owner": {Path: "x"},
	} {
		save(t, h, "bad", b)
		if _, err := h.status("w1:p1"); err == nil || errors.Is(err, errNotAttached) {
			t.Fatal(name, err)
		}
	}
	save(t, h, "bad", binding{})
	if _, err := h.status("w1:p1"); !errors.Is(err, errNotAttached) {
		t.Fatal("detached binding:", err)
	}
	list := newList(t, sample)
	save(t, h, "own", binding{Path: list, Owner: paneInfo{ID: "w1:p1", Terminal: "t1"}})
	s, err := h.status("w1:p1")
	if err != nil || !s.Writable || s.Total != 3 || s.Done != 1 || s.Waiting != 1 || s.Open != 1 || s.Revision == "" {
		t.Fatalf("%+v %v", s, err)
	}
	if err := os.WriteFile(list, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := h.status("w1:p1"); err == nil || errors.Is(err, errNotAttached) {
		t.Fatal("broken list:", err)
	}
	failing := fakeSocket(t, `{"error":{"message":"no such pane"}}`)
	if _, err := failing.status("w1:p1"); err == nil || errors.Is(err, errNotAttached) {
		t.Fatal("pane error:", err)
	}
}

func TestStatusTextStripsControls(t *testing.T) {
	var out bytes.Buffer
	if err := (boardStatus{Path: "a\x1b[2J\nwritable: true", UpdatedAt: "x\ny"}).print(&out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); strings.Contains(got, "\x1b") || strings.Count(got, "\n") != 4 {
		t.Fatalf("%q", got)
	}
}
