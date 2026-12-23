package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Use the installed executable for long-lived views even when invoked via go run.
func (h herdr) connect(owner, path string) error {
	work, err := h.pane(owner)
	if err != nil {
		return err
	}
	if work.ID != owner || work.Terminal == "" {
		return errors.New("invalid work pane")
	}
	if current, err := h.bindingFor(owner); err == nil && current.Owner.Terminal != work.Terminal {
		return errors.New("cannot attach to a task board view")
	}
	file := h.bindingFile(work)
	b, err := readBinding(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if b != (binding{}) && (b.Owner.Terminal != work.Terminal || b.Path != path) {
		return errors.New("work pane or list mismatch")
	}
	invoke := func(args ...string) (string, error) {
		cmd := exec.Command("task-board", args...)
		cmd.Env = append(os.Environ(), "HERDR_SOCKET_PATH="+h.socket, "TASK_BOARD_STATE_DIR="+h.state)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		return strings.TrimSuffix(string(out), "\n"), err
	}
	if _, err := invoke("attach", "--pane", owner, "--list", path); err != nil {
		return fmt.Errorf("attach failed, preserve list and retry connect: %w", err)
	}
	visible, err := invoke("visible", "--pane", owner)
	if err != nil {
		return err
	}
	file = h.bindingFile(work)
	b, err = readBinding(file)
	if err != nil {
		return err
	}
	if visible != path || b.Owner.Terminal != work.Terminal || b.Path != path || !h.exists(work) {
		return errors.New("unexpected task board binding")
	}
	// Herdr draws the list itself, so only the binding can be confirmed here.
	fmt.Println(path, "bound (display not verified)")
	return nil
}
