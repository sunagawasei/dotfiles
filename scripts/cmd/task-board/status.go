package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type boardStatus struct {
	Attached  bool   `json:"attached"`
	Path      string `json:"path"`
	Writable  bool   `json:"writable"`
	Total     int    `json:"total"`
	Done      int    `json:"done"`
	Active    int    `json:"active"`
	Waiting   int    `json:"waiting"`
	Open      int    `json:"open"`
	UpdatedAt string `json:"updated_at"`
	Revision  string `json:"revision"`
}

// attachedList reports errNotAttached only when every binding was readable and none matched,
// so that a broken Herdr or state directory is never mistaken for "no list".
func (h herdr) attachedList(pane string) (string, error) {
	if pane == "" {
		return "", errors.New("run this from a Herdr pane")
	}
	var result struct{ Pane paneInfo }
	if err := h.socketRequest("pane.get", map[string]string{"pane_id": pane}, &result); err != nil {
		return "", fmt.Errorf("resolve Herdr pane %q: %w", pane, err)
	}
	if result.Pane.Terminal == "" {
		return "", fmt.Errorf("cannot resolve Herdr pane %q", pane)
	}
	entries, err := os.ReadDir(h.state)
	if errors.Is(err, os.ErrNotExist) {
		return "", errNotAttached
	}
	if err != nil {
		return "", err
	}
	var broken error
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		b, err := readBinding(filepath.Join(h.state, entry.Name()))
		if err != nil {
			broken = fmt.Errorf("broken task board binding %s: %w", entry.Name(), err)
			continue
		}
		// detach leaves the zero value; a half-filled binding is damage, not "no list".
		if b != (binding{}) && (b.Path == "" || b.Owner.Terminal == "") {
			broken = fmt.Errorf("broken task board binding %s: missing path or owner", entry.Name())
			continue
		}
		if b.Path != "" && (b.Owner.Terminal == result.Pane.Terminal || b.Full.Terminal == result.Pane.Terminal) {
			return b.Path, nil
		}
	}
	if broken != nil {
		return "", broken
	}
	return "", errNotAttached
}

func (h herdr) status(pane string) (boardStatus, error) {
	path, err := h.attachedList(pane)
	if err != nil {
		return boardStatus{}, err
	}
	b, err := loadBoard(path)
	if err != nil {
		return boardStatus{}, fmt.Errorf("read %s: %w", path, err)
	}
	g := splitTasks(b.Tasks)
	return boardStatus{
		Attached: true, Path: path, Writable: writableList(path, b), Total: len(b.Tasks),
		Done: len(g.Done), Active: len(g.Active), Waiting: len(g.Waiting), Open: len(g.Open),
		UpdatedAt: stringField(b.fields, "updated_at"), Revision: b.revision,
	}, nil
}

func runStatus(out io.Writer, pane string, asJSON bool) error {
	h, err := newHerdr()
	if err != nil {
		return err
	}
	s, err := h.status(ownerPane(pane))
	if errors.Is(err, errNotAttached) {
		if asJSON {
			_, err = fmt.Fprintln(out, `{"attached":false}`)
		} else {
			_, err = fmt.Fprintln(out, "no task board attached")
		}
		return err
	}
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(out).Encode(s)
	}
	return s.print(out)
}

// print keeps values read from disk from writing terminal control sequences.
func (s boardStatus) print(out io.Writer) error {
	_, err := fmt.Fprintf(out, "%s\nwritable: %t, total: %d, done: %d, active: %d, waiting: %d, open: %d\nupdated_at: %s\nrevision: %s\n",
		terminalText(s.Path, 4096), s.Writable, s.Total, s.Done, s.Active, s.Waiting, s.Open, terminalText(s.UpdatedAt, 64), s.Revision)
	return err
}
