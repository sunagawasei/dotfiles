package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type herdr struct {
	bin    string
	socket string
	state  string
}

type paneInfo struct {
	ID        string `json:"pane_id"`
	Terminal  string `json:"terminal_id"`
	Tab       string `json:"tab_id"`
	Workspace string `json:"workspace_id"`
}

type paneRect struct {
	X, Y, Width, Height int
}

type tabLayout struct {
	Zoomed bool
	Panes  []struct {
		ID   string `json:"pane_id"`
		Rect paneRect
	}
}

func (l tabLayout) rect(id string) paneRect {
	for _, pane := range l.Panes {
		if pane.ID == id {
			return pane.Rect
		}
	}
	return paneRect{}
}

type layoutNode struct {
	Type      string
	Direction string
	PaneID    string `json:"pane_id"`
	First     *layoutNode
	Second    *layoutNode
}

func (n *layoutNode) stripSplit(owner, strip string, path []bool) ([]bool, bool) {
	if n == nil || n.Type != "split" || n.First == nil || n.Second == nil {
		return nil, false
	}
	if n.Direction == "down" && n.First.PaneID == owner && n.Second.PaneID == strip {
		return path, true
	}
	if found, ok := n.First.stripSplit(owner, strip, append(path, false)); ok {
		return found, true
	}
	return n.Second.stripSplit(owner, strip, append(path, true))
}

type binding struct {
	Path  string
	Owner paneInfo
	Strip paneInfo
	Full  paneInfo
}

func ownerPane(explicit string) string {
	for _, id := range []string{explicit, os.Getenv("HERDR_ACTIVE_PANE_ID"), os.Getenv("HERDR_PANE_ID")} {
		if id != "" {
			return id
		}
	}
	return ""
}

func newHerdr() (herdr, error) {
	h := herdr{bin: os.Getenv("HERDR_BIN_PATH"), socket: os.Getenv("HERDR_SOCKET_PATH")}
	if h.bin == "" {
		h.bin = "herdr"
	}
	if h.socket == "" {
		status, err := h.command("status", "server")
		if err != nil {
			return h, err
		}
		for line := range strings.SplitSeq(string(status), "\n") {
			if value, ok := strings.CutPrefix(line, "socket: "); ok {
				h.socket = value
				break
			}
		}
	}
	if h.socket == "" {
		return h, errors.New("no Herdr server socket")
	}
	if state := os.Getenv("TASK_BOARD_STATE_DIR"); state != "" {
		h.state = state
		return h, nil
	}
	root := os.Getenv("XDG_STATE_HOME")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return h, err
		}
		root = filepath.Join(home, ".local", "state")
	}
	key := sha256.Sum256([]byte(h.socket))
	h.state = filepath.Join(root, "task-board", fmt.Sprintf("%x", key[:]))
	return h, nil
}

func (h herdr) command(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, h.bin, args...)
	if h.socket != "" {
		cmd.Env = append(os.Environ(), "HERDR_SOCKET_PATH="+h.socket)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("herdr %s: %w %s", strings.Join(args[:min(len(args), 2)], " "), err, bytes.TrimSpace(out))
	}
	return out, nil
}

func (h herdr) request(result any, args ...string) error {
	raw, err := h.command(args...)
	if err != nil {
		return err
	}
	var envelope struct{ Result json.RawMessage }
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return err
	}
	return json.Unmarshal(envelope.Result, result)
}

func (h herdr) pane(id string) (paneInfo, error) {
	var result struct{ Pane paneInfo }
	err := h.request(&result, "pane", "get", id)
	return result.Pane, err
}

func (h herdr) exists(p paneInfo) bool {
	if p.ID == "" || p.Terminal == "" {
		return false
	}
	live, err := h.pane(p.ID)
	return err == nil && live == p
}

func (h herdr) focus(p paneInfo) error {
	if !h.exists(p) {
		return errors.New("the task board's pane is no longer available")
	}
	return h.socketRequest("pane.focus", map[string]string{"pane_id": p.ID}, nil)
}

func (h herdr) socketRequest(method string, params, result any) error {
	conn, err := net.DialTimeout("unix", h.socket, 2*time.Second)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	req := struct {
		ID     string `json:"id"`
		Method string `json:"method"`
		Params any    `json:"params"`
	}{"task-board", method, params}
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return err
	}
	var reply struct {
		Error  *struct{ Message string }
		Result json.RawMessage
	}
	if err := json.NewDecoder(conn).Decode(&reply); err != nil {
		return err
	}
	if reply.Error != nil {
		return errors.New(reply.Error.Message)
	}
	if result != nil {
		return json.Unmarshal(reply.Result, result)
	}
	return nil
}

func (h herdr) layout(pane string) (tabLayout, error) {
	var result struct{ Layout tabLayout }
	err := h.socketRequest("pane.layout", map[string]string{"pane_id": pane}, &result)
	return result.Layout, err
}

func stripRatio(total, stripHeight int) float64 {
	if total <= 0 {
		return 0.8
	}
	return min(0.9, max(0.5, 1-float64(stripHeight)/float64(total)))
}

func (h herdr) sizeStrip(b binding, rows, wanted int) (hasHeader bool) {
	layout, err := h.layout(b.Strip.ID)
	if err != nil || layout.Zoomed {
		return
	}
	owner, strip := layout.rect(b.Owner.ID), layout.rect(b.Strip.ID)
	if owner.Height == 0 || strip.Height == 0 || owner.X != strip.X || owner.Width != strip.Width || owner.Y+owner.Height != strip.Y {
		return
	}
	frame := strip.Height - rows
	// Two borders plus the optional Herdr title bar.
	hasHeader = frame == 3
	if frame < 0 || frame > 3 {
		// Without a Herdr client the PTY can still have the unsplit terminal height.
		frame = 2
	}
	total := owner.Height + strip.Height
	ratio := stripRatio(total, wanted+frame)
	if strip.Height == total-int(math.Round(float64(float32(total)*float32(ratio)))) {
		return
	}
	var exported struct {
		Layout struct{ Root *layoutNode }
	}
	if h.socketRequest("layout.export", map[string]string{"pane_id": b.Strip.ID}, &exported) != nil {
		return
	}
	// Only resize the split made for this pair, even if either pane was subsequently moved.
	if path, ok := exported.Layout.Root.stripSplit(b.Owner.ID, b.Strip.ID, []bool{}); ok {
		_ = h.socketRequest("layout.set_split_ratio", map[string]any{"pane_id": b.Strip.ID, "path": path, "ratio": ratio}, nil)
	}
	return hasHeader
}

// normalize places the strip directly under its owner pane, whichever order the panes were opened in.
// Moving within one tab is a no-op in Herdr, so the strip goes through a temporary tab and back.
func (h herdr) normalize(b binding) (moved bool, err error) {
	if !h.exists(b.Owner) || !h.exists(b.Strip) {
		return false, nil
	}
	layout, err := h.layout(b.Strip.ID)
	if err != nil || layout.Zoomed {
		return false, err
	}
	var exported struct {
		Layout struct{ Root *layoutNode }
	}
	if err := h.socketRequest("layout.export", map[string]string{"pane_id": b.Strip.ID}, &exported); err != nil {
		return false, err
	}
	if _, ok := exported.Layout.Root.stripSplit(b.Owner.ID, b.Strip.ID, []bool{}); ok {
		return false, nil
	}
	owner, strip := layout.rect(b.Owner.ID), layout.rect(b.Strip.ID)
	ratio := stripRatio(owner.Height+strip.Height, strip.Height)
	if _, err := h.command("pane", "move", b.Strip.ID, "--new-tab", "--workspace", b.Strip.Workspace, "--no-focus"); err != nil {
		return false, err
	}
	if _, err := h.command("pane", "move", b.Strip.ID, "--tab", b.Owner.Tab, "--split", "down", "--target-pane", b.Owner.ID,
		"--ratio", strconv.FormatFloat(ratio, 'f', 3, 64), "--no-focus"); err != nil {
		return true, fmt.Errorf("the task board strip is left in its own tab: %w", err)
	}
	return true, nil
}

func (h herdr) bindingPath(owner string) string {
	key := sha256.Sum256([]byte(owner))
	return filepath.Join(h.state, fmt.Sprintf("%x.json", key[:]))
}

func readBinding(path string) (binding, error) {
	var b binding
	raw, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(raw, &b)
	}
	return b, err
}

func (h herdr) bindingFor(pane string) (binding, error) {
	if pane == "" {
		return binding{}, errors.New("run this from a Herdr pane")
	}
	entries, err := os.ReadDir(h.state)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return binding{}, err
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		b, err := readBinding(filepath.Join(h.state, entry.Name()))
		if err != nil {
			continue
		}
		for _, candidate := range []paneInfo{b.Owner, b.Strip, b.Full} {
			if candidate.ID == pane && h.exists(candidate) {
				return b, nil
			}
		}
	}
	return binding{}, errors.New("no task board attached; use task-board attach --list FILE")
}

func (h herdr) update(owner string, change func(*binding) error) error {
	if owner == "" {
		return errors.New("run this from a Herdr pane")
	}
	if err := os.MkdirAll(h.state, 0700); err != nil {
		return err
	}
	path := h.bindingPath(owner)
	return withLock(path+".lock", func() error {
		b, err := readBinding(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := change(&b); err != nil {
			return err
		}
		return writeJSON(path, b, 0600)
	})
}

func shellQuote(arg string) string {
	return "'" + strings.ReplaceAll(arg, "'", "'\\''") + "'"
}

func (h herdr) start(pane, mode, owner string) error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	log := filepath.Join(h.state, pane+".log")
	cmd := "exec env " + shellQuote("HERDR_SOCKET_PATH="+h.socket) + " " + shellQuote("TASK_BOARD_STATE_DIR="+h.state) +
		" " + shellQuote(bin) + " " + mode + " --pane " + shellQuote(owner) + " 2>" + shellQuote(log)
	_, err = h.command("pane", "run", pane, cmd)
	return err
}

func attach(path, owner string, wanted int) error {
	h, err := newHerdr()
	if err != nil {
		return err
	}
	var strip paneInfo
	err = h.update(owner, func(b *binding) error {
		ownerInfo, err := h.pane(owner)
		if err != nil || ownerInfo.ID != owner {
			return fmt.Errorf("cannot resolve Herdr pane %q: %v", owner, err)
		}
		if b.Owner == ownerInfo && h.exists(b.Strip) {
			if b.Path != path {
				return errors.New("detach the current task board before attaching another")
			}
			strip = b.Strip
			return nil
		}
		layout, err := h.layout(owner)
		if err != nil {
			return err
		}
		ratio := stripRatio(layout.rect(owner).Height, wanted+3)
		var split struct{ Pane paneInfo }
		if err := h.request(&split, "pane", "split", "--pane", owner, "--direction", "down",
			"--ratio", strconv.FormatFloat(ratio, 'f', 3, 64), "--cwd", filepath.Dir(filepath.Dir(filepath.Dir(path))), "--no-focus"); err != nil {
			return err
		}
		full := paneInfo{}
		if b.Owner == ownerInfo && b.Path == path {
			full = b.Full
		}
		*b = binding{Path: path, Owner: ownerInfo, Strip: split.Pane, Full: full}
		strip = split.Pane
		if err := h.start(b.Strip.ID, "strip", owner); err != nil {
			h.close(b.Strip)
			return err
		}
		_, _ = h.command("pane", "rename", b.Strip.ID, "TASKS")
		return nil
	})
	if err != nil {
		return err
	}
	// The target pane inherits its font setting from Herdr, independently of the caller.
	if _, err := h.command("pane", "wait-output", strip.ID, "--regex", summaryPattern.String(), "--source", "visible", "--timeout", "3500"); err != nil {
		if log, readErr := os.ReadFile(filepath.Join(h.state, strip.ID+".log")); readErr == nil && len(log) != 0 {
			return fmt.Errorf("start task board: %s", bytes.TrimSpace(log))
		}
		return err
	}
	return nil
}

func (h herdr) open(owner string) error {
	return h.update(owner, func(b *binding) error {
		if !h.exists(b.Owner) {
			return errors.New("the work pane is no longer available")
		}
		if h.exists(b.Full) {
			return h.focus(b.Full)
		}
		var result struct {
			Root paneInfo `json:"root_pane"`
		}
		if err := h.request(&result, "tab", "create", "--workspace", b.Owner.Workspace, "--cwd",
			filepath.Dir(filepath.Dir(filepath.Dir(b.Path))), "--label", "Tasks · "+listName(b.Path), "--no-focus"); err != nil {
			return err
		}
		b.Full = result.Root
		if err := h.start(b.Full.ID, "full", owner); err != nil {
			_ = h.closeTab(b.Full)
			return err
		}
		if err := h.focus(b.Full); err != nil {
			_ = h.closeTab(b.Full)
			return err
		}
		return nil
	})
}

func (h herdr) close(p paneInfo) {
	if h.exists(p) {
		_, _ = h.command("pane", "close", p.ID)
	}
}

func (h herdr) closeTab(p paneInfo) error {
	if !h.exists(p) {
		return nil
	}
	var result struct {
		Tab struct {
			Panes int `json:"pane_count"`
		}
	}
	if err := h.request(&result, "tab", "get", p.Tab); err != nil {
		return err
	}
	var err error
	if result.Tab.Panes > 1 {
		_, err = h.command("pane", "close", p.ID)
	} else {
		_, err = h.command("tab", "close", p.Tab)
	}
	return err
}

func runHerdr(command, pane string) error {
	h, err := newHerdr()
	if err != nil {
		return err
	}
	pane = ownerPane(pane)
	switch command {
	case "strip", "full":
		return runView(h, pane, command == "full")
	}
	b, err := h.bindingFor(pane)
	if err != nil {
		return err
	}
	switch command {
	case "toggle":
		if pane == b.Full.ID {
			return h.focus(b.Owner)
		}
		return h.open(b.Owner.ID)
	case "normalize":
		_, err := h.normalize(b)
		return err
	case "visible":
		if !h.exists(b.Strip) {
			return errors.New("the task board strip is closed")
		}
		fmt.Println(b.Path)
	case "detach":
		return h.update(b.Owner.ID, func(b *binding) error {
			if err := h.closeTab(b.Full); err != nil {
				return err
			}
			if h.exists(b.Strip) {
				if _, err := h.command("pane", "close", b.Strip.ID); err != nil {
					return err
				}
			}
			*b = binding{}
			return nil
		})
	}
	return nil
}
