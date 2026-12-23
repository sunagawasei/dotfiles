package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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

func (h herdr) checkView(p paneInfo, owner string) error {
	var result struct {
		Info struct {
			ID        string                    `json:"pane_id"`
			Processes []struct{ Argv []string } `json:"foreground_processes"`
		} `json:"process_info"`
	}
	if err := h.request(&result, "pane", "process-info", "--pane", p.ID); err != nil {
		return err
	}
	if result.Info.ID == p.ID && len(result.Info.Processes) == 1 {
		a := result.Info.Processes[0].Argv
		if len(a) == 4 && filepath.Base(a[0]) == "task-board" && a[1] == "full" && a[2] == "--pane" && a[3] == owner && h.exists(p) {
			return nil
		}
	}
	return fmt.Errorf("cannot verify full pane %s", p.ID)
}

func (h herdr) exclusive(b binding, live map[string]paneInfo) error {
	entries, err := os.ReadDir(h.state)
	if err != nil {
		return err
	}
	alive := make(map[string]bool, len(live))
	for _, p := range live {
		alive[p.Terminal] = true
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") || e.Name() == filepath.Base(h.bindingFile(b.Owner)) {
			continue
		}
		other, err := readBinding(filepath.Join(h.state, e.Name()))
		if err != nil {
			return err
		}
		for _, p := range []paneInfo{other.Owner, other.Full} {
			if p.Terminal != "" && (p.Terminal == b.Full.Terminal || (other.Path == b.Path && alive[p.Terminal])) {
				return errors.New("task board is shared")
			}
		}
	}
	return nil
}

func (h herdr) wrapup(owner, path string) error {
	work, err := h.pane(owner)
	if err != nil || work.Terminal == "" {
		return errors.New("work pane missing")
	}
	if _, err := os.Stat(h.bindingFile(work)); err != nil {
		return err
	}
	return h.update(owner, func(b *binding) error {
		if *b == (binding{}) {
			return nil
		}
		if b.Owner.Terminal != work.Terminal || b.Path != path {
			return errors.New("work pane or list mismatch")
		}
		live, err := h.panes()
		if err != nil {
			return err
		}
		if err := h.exclusive(*b, live); err != nil {
			return err
		}
		if full, ok := h.current(b.Full); ok {
			if full.ID == owner || full.Tab == work.Tab {
				return errors.New("unexpected view layout")
			}
			for _, q := range live {
				if q.Tab == full.Tab && q.ID != full.ID {
					return errors.New("full tab is shared")
				}
			}
			if err := h.checkView(full, b.Owner.ID); err != nil {
				return err
			}
			// Closing the last pane removes its tab without targeting any newly added sibling.
			if _, err := h.command("pane", "close", full.ID); err != nil {
				return err
			}
		}
		if h.exists(b.Full) || !h.exists(work) {
			return errors.New("could not confirm cleanup")
		}
		*b = binding{}
		return nil
	})
}
