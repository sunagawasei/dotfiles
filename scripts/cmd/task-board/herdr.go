package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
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

type binding struct {
	Path  string
	Owner paneInfo
	Full  paneInfo
}

var errNotAttached = errors.New("no task board attached; use task-board attach --list FILE")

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

func (h herdr) panes() (map[string]paneInfo, error) {
	var result struct{ Panes []paneInfo }
	if err := h.request(&result, "pane", "list"); err != nil {
		return nil, err
	}
	live := make(map[string]paneInfo)
	for _, p := range result.Panes {
		live[p.ID] = p
	}
	return live, nil
}

// current follows a pane by its terminal, because moving a pane changes its public IDs.
func (h herdr) current(p paneInfo) (paneInfo, bool) {
	if p.ID == "" || p.Terminal == "" {
		return paneInfo{}, false
	}
	if live, err := h.pane(p.ID); err == nil && live.Terminal == p.Terminal {
		return live, true
	}
	panes, err := h.panes()
	if err != nil {
		return paneInfo{}, false
	}
	for _, live := range panes {
		if live.Terminal == p.Terminal {
			return live, true
		}
	}
	return paneInfo{}, false
}

func (h herdr) exists(p paneInfo) bool {
	_, ok := h.current(p)
	return ok
}

func (h herdr) focus(p paneInfo) error {
	live, ok := h.current(p)
	if !ok {
		return errors.New("the task board's pane is no longer available")
	}
	return h.socketRequest("pane.focus", map[string]string{"pane_id": live.ID}, nil)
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

// bindingFile finds the owner's binding by terminal, including files written under a pane ID by older versions.
func (h herdr) bindingFile(owner paneInfo) string {
	entries, _ := os.ReadDir(h.state)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		file := filepath.Join(h.state, entry.Name())
		if b, err := readBinding(file); err == nil && owner.Terminal != "" && b.Owner.Terminal == owner.Terminal {
			return file
		}
	}
	key := sha256.Sum256([]byte(owner.Terminal))
	return filepath.Join(h.state, fmt.Sprintf("%x.json", key[:]))
}

func (h herdr) ownerFile(owner string) (string, error) {
	p, err := h.pane(owner)
	if err != nil {
		return "", err
	}
	if p.Terminal == "" {
		return "", fmt.Errorf("cannot resolve Herdr pane %q", owner)
	}
	return h.bindingFile(p), nil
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
	b, _, err := h.findBinding(pane)
	return b, err
}

// findBinding also returns the file, which stays valid after the owner pane is gone.
func (h herdr) findBinding(pane string) (binding, string, error) {
	if pane == "" {
		return binding{}, "", errors.New("run this from a Herdr pane")
	}
	entries, err := os.ReadDir(h.state)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return binding{}, "", err
	}
	target, targetErr := h.pane(pane)
	for _, entry := range entries {
		if targetErr != nil || target.Terminal == "" || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		file := filepath.Join(h.state, entry.Name())
		b, err := readBinding(file)
		if err != nil {
			continue
		}
		for _, candidate := range []paneInfo{b.Owner, b.Full} {
			if candidate.Terminal == target.Terminal {
				return b, file, nil
			}
		}
	}
	return binding{}, "", errNotAttached
}

func (h herdr) update(owner string, change func(*binding) error) error {
	if owner == "" {
		return errors.New("run this from a Herdr pane")
	}
	if err := os.MkdirAll(h.state, 0700); err != nil {
		return err
	}
	path, err := h.ownerFile(owner)
	if err != nil {
		return err
	}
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

func (h herdr) start(pane, owner string) error {
	bin, err := os.Executable()
	if err != nil {
		return err
	}
	log := filepath.Join(h.state, pane+".log")
	cmd := "exec env " + shellQuote("HERDR_SOCKET_PATH="+h.socket) + " " + shellQuote("TASK_BOARD_STATE_DIR="+h.state) +
		" " + shellQuote(bin) + " full --pane " + shellQuote(owner) + " 2>" + shellQuote(log)
	_, err = h.command("pane", "run", pane, cmd)
	return err
}

// attach only records the binding: Herdr draws the list inside the owner pane.
func attach(path, owner string) error {
	h, err := newHerdr()
	if err != nil {
		return err
	}
	return h.update(owner, func(b *binding) error {
		ownerInfo, err := h.pane(owner)
		if err != nil || ownerInfo.ID != owner {
			return fmt.Errorf("cannot resolve Herdr pane %q: %v", owner, err)
		}
		if b.Owner.Terminal == ownerInfo.Terminal {
			if b.Path == path {
				return nil
			}
			return errors.New("detach the current task board before attaching another")
		}
		*b = binding{Path: path, Owner: ownerInfo}
		return nil
	})
}

func (h herdr) open(owner string) error {
	return h.update(owner, func(b *binding) error {
		work, ok := h.current(b.Owner)
		if !ok {
			return errors.New("the work pane is no longer available")
		}
		if h.exists(b.Full) {
			return h.focus(b.Full)
		}
		// The new view is started with the owner's current ID, so record that one.
		b.Owner = work
		var result struct {
			Root paneInfo `json:"root_pane"`
		}
		if err := h.request(&result, "tab", "create", "--workspace", work.Workspace, "--cwd",
			filepath.Dir(filepath.Dir(filepath.Dir(b.Path))), "--label", "Tasks · "+listName(b.Path), "--no-focus"); err != nil {
			return err
		}
		b.Full = result.Root
		if err := h.start(b.Full.ID, work.ID); err != nil {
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

func (h herdr) closeTab(p paneInfo) error {
	p, ok := h.current(p)
	if !ok {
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
	case "full":
		return runView(h, pane)
	}
	b, file, err := h.findBinding(pane)
	if err != nil {
		return err
	}
	switch command {
	case "toggle":
		if pane == b.Full.ID {
			return h.focus(b.Owner)
		}
		work, ok := h.current(b.Owner)
		if !ok {
			return errors.New("the work pane is no longer available")
		}
		return h.open(work.ID)
	case "visible":
		if !h.exists(b.Owner) {
			return errors.New("the work pane is no longer available")
		}
		fmt.Println(b.Path)
	case "detach":
		return h.detach(file, b)
	}
	return nil
}

// detach works on the file it found: the owner pane may be gone and its public ID reused.
func (h herdr) detach(file string, found binding) error {
	return withLock(file+".lock", func() error {
		b, err := readBinding(file)
		if err != nil {
			return err
		}
		if b.Owner.Terminal != found.Owner.Terminal || b.Path != found.Path {
			return errors.New("the task board changed; try again")
		}
		if err := h.closeTab(b.Full); err != nil {
			return err
		}
		return writeJSON(file, binding{}, 0600)
	})
}
