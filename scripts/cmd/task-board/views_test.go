package main

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeHerdr answers CLI calls from files in dir and records the calls that change panes.
func fakeHerdr(t *testing.T, replies map[string]string) (herdr, func() string) {
	t.Helper()
	dir := t.TempDir()
	h := herdr{bin: filepath.Join(dir, "herdr"), state: filepath.Join(dir, "state")}
	script := `#!/bin/sh
d=$(dirname "$0")
case "$1 $2" in
"pane list") cat "$d/list" ;;
"pane get") cat "$d/get-$3" 2>/dev/null || exit 1 ;;
"pane process-info") cat "$d/info" ;;
"tab get") echo '{"result":{"tab":{"pane_count":1}}}' ;;
"pane close") echo "$*" >>"$d/log"; printf '%s' '{"result":{"panes":[{"pane_id":"w2:p1","terminal_id":"work"}]}}' >"$d/list"; /bin/rm "$d/get-$3" ;;
*) echo "$*" >>"$d/log" ;;
esac
`
	if err := os.WriteFile(h.bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	for name, body := range replies {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(h.state, 0700); err != nil {
		t.Fatal(err)
	}
	return h, func() string {
		raw, _ := os.ReadFile(filepath.Join(dir, "log"))
		return string(raw)
	}
}

func save(t *testing.T, h herdr, name string, b binding) string {
	t.Helper()
	file := filepath.Join(h.state, name+".json")
	if err := writeJSON(file, b, 0600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestDetachAfterOwnerClosedLeavesReusedID(t *testing.T) {
	h, calls := fakeHerdr(t, map[string]string{
		"list":      `{"result":{"panes":[{"pane_id":"w1:p1","terminal_id":"other"},{"pane_id":"w1:p9","terminal_id":"full","tab_id":"w1:t2"}]}}`,
		"get-w1:p1": `{"result":{"pane":{"pane_id":"w1:p1","terminal_id":"other"}}}`,
		"get-w1:p9": `{"result":{"pane":{"pane_id":"w1:p9","terminal_id":"full","tab_id":"w1:t2"}}}`,
	})
	own := binding{Path: "a", Owner: paneInfo{ID: "w1:p1", Terminal: "work"}, Full: paneInfo{ID: "w1:p9", Terminal: "full"}}
	file := save(t, h, "own", own)
	otherBinding := binding{Path: "b", Owner: paneInfo{ID: "w1:p1", Terminal: "other"}}
	other := save(t, h, "other", otherBinding)
	found, foundFile, err := h.findBinding("w1:p9")
	if err != nil || foundFile != file {
		t.Fatal(foundFile, err)
	}
	if err := h.detach(foundFile, found); err != nil {
		t.Fatal(err)
	}
	if b, _ := readBinding(file); b != (binding{}) {
		t.Fatalf("own binding remains: %+v", b)
	}
	if b, _ := readBinding(other); b != otherBinding {
		t.Fatalf("other binding changed: %+v", b)
	}
	if got := calls(); strings.TrimSpace(got) != "tab close w1:t2" {
		t.Fatalf("calls: %q", got)
	}
}

func TestWrapupFollowsTerminals(t *testing.T) {
	replies := map[string]string{
		"list":      `{"result":{"panes":[{"pane_id":"w2:p1","terminal_id":"work","tab_id":"w2:t1"},{"pane_id":"w1:p9","terminal_id":"full","tab_id":"w1:t2"}]}}`,
		"get-w2:p1": `{"result":{"pane":{"pane_id":"w2:p1","terminal_id":"work","tab_id":"w2:t1"}}}`,
		"get-w1:p9": `{"result":{"pane":{"pane_id":"w1:p9","terminal_id":"full","tab_id":"w1:t2"}}}`,
		// The view was opened before the work pane moved, so it still names the old ID.
		"info": `{"result":{"process_info":{"pane_id":"w1:p9","foreground_processes":[{"argv":["/x/task-board","full","--pane","w1:p1"]}]}}}`,
	}
	own := binding{Path: "a", Owner: paneInfo{ID: "w1:p1", Terminal: "work"}, Full: paneInfo{ID: "w1:p9", Terminal: "full"}}

	h, _ := fakeHerdr(t, replies)
	save(t, h, "own", own)
	// A live owner of the same list, stored under an ID it no longer has.
	shared := save(t, h, "shared", binding{Path: "a", Owner: paneInfo{ID: "w9:p9", Terminal: "full"}})
	if err := h.wrapup("w2:p1", "a"); err == nil || err.Error() != "task board is shared" {
		t.Fatal(err)
	}
	// A binding left from before a restart must not count, even if its ID is live again.
	if err := writeJSON(shared, binding{Path: "a", Owner: paneInfo{ID: "w2:p1", Terminal: "dead"}}, 0600); err != nil {
		t.Fatal(err)
	}
	if err := h.wrapup("w2:p1", "a"); err != nil {
		t.Fatal(err)
	}
}

// A view opened after the work pane moved is started with the new ID.
func TestOpenAfterMoveThenWrapup(t *testing.T) {
	h, calls := fakeHerdr(t, map[string]string{
		"list":      `{"result":{"panes":[{"pane_id":"w2:p1","terminal_id":"work","tab_id":"w2:t1"}]}}`,
		"get-w2:p1": `{"result":{"pane":{"pane_id":"w2:p1","terminal_id":"work","tab_id":"w2:t1"}}}`,
	})
	file := save(t, h, "own", binding{Path: "a", Owner: paneInfo{ID: "w1:p1", Terminal: "work"}})
	dir := filepath.Dir(h.bin)
	// The fake only logs "tab create", so hand it the pane it would have made.
	script, err := os.ReadFile(h.bin)
	if err != nil {
		t.Fatal(err)
	}
	create := `"tab create") echo '{"result":{"root_pane":{"pane_id":"w2:p9","terminal_id":"full","tab_id":"w2:t2"}}}' ;;
"pane list")`
	if err := os.WriteFile(h.bin, []byte(strings.Replace(string(script), `"pane list")`, create, 1)), 0700); err != nil {
		t.Fatal(err)
	}
	// Focusing goes through the socket; answering it lets open() persist the binding.
	sockets, err := os.MkdirTemp("", "tb")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockets) })
	h.socket = filepath.Join(sockets, "s")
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
		_, _ = conn.Write([]byte(`{"result":{}}` + "\n"))
	}()
	if err := os.WriteFile(filepath.Join(dir, "get-w2:p9"), []byte(`{"result":{"pane":{"pane_id":"w2:p9","terminal_id":"full","tab_id":"w2:t2"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	// Until the tab is created the view pane is not listed, so open() makes a new one.
	if err := h.open("w2:p1"); err != nil {
		t.Fatal(err)
	}
	if got := calls(); !strings.Contains(got, "full --pane 'w2:p1'") {
		t.Fatalf("calls: %q", got)
	}
	_ = os.WriteFile(filepath.Join(dir, "list"), []byte(`{"result":{"panes":[{"pane_id":"w2:p1","terminal_id":"work","tab_id":"w2:t1"},{"pane_id":"w2:p9","terminal_id":"full","tab_id":"w2:t2"}]}}`), 0600)
	_ = os.WriteFile(filepath.Join(dir, "info"), []byte(`{"result":{"process_info":{"pane_id":"w2:p9","foreground_processes":[{"argv":["/x/task-board","full","--pane","w2:p1"]}]}}}`), 0600)
	if b, _ := readBinding(file); b.Owner.ID != "w2:p1" || b.Full.Terminal != "full" {
		t.Fatalf("binding: %+v", b)
	}
	if err := h.wrapup("w2:p1", "a"); err != nil {
		t.Fatal(err)
	}
}

func TestWrapupRefusesMovedSharedOwner(t *testing.T) {
	h, _ := fakeHerdr(t, map[string]string{
		"list":      `{"result":{"panes":[{"pane_id":"w2:p1","terminal_id":"work","tab_id":"w2:t1"},{"pane_id":"w3:p1","terminal_id":"peer","tab_id":"w3:t1"}]}}`,
		"get-w2:p1": `{"result":{"pane":{"pane_id":"w2:p1","terminal_id":"work","tab_id":"w2:t1"}}}`,
	})
	save(t, h, "own", binding{Path: "a", Owner: paneInfo{ID: "w2:p1", Terminal: "work"}})
	save(t, h, "peer", binding{Path: "a", Owner: paneInfo{ID: "w1:p5", Terminal: "peer"}})
	if err := h.wrapup("w2:p1", "a"); err == nil || err.Error() != "task board is shared" {
		t.Fatal(err)
	}
}
