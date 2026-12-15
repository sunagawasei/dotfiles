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

func (h herdr) checkView(p paneInfo, mode, owner string) error {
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
		if len(a) == 4 && filepath.Base(a[0]) == "task-board" && a[1] == mode && a[2] == "--pane" && a[3] == owner && h.exists(p) {
			return nil
		}
	}
	return fmt.Errorf("cannot verify %s pane %s", mode, p.ID)
}

func (h herdr) exclusive(b binding, live map[string]paneInfo) error {
	entries, err := os.ReadDir(h.state)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") || e.Name() == filepath.Base(h.bindingPath(b.Owner.ID)) {
			continue
		}
		other, err := readBinding(filepath.Join(h.state, e.Name()))
		if err != nil {
			return err
		}
		for _, p := range []paneInfo{other.Owner, other.Strip, other.Full} {
			if p.ID != "" && (p.ID == b.Strip.ID || p.ID == b.Full.ID || (other.Path == b.Path && live[p.ID].ID != "")) {
				return errors.New("task board is shared")
			}
		}
	}
	return nil
}

func (h herdr) wrapup(owner, path string) error {
	if _, err := os.Stat(h.bindingPath(owner)); err != nil {
		return err
	}
	return h.update(owner, func(b *binding) error {
		if *b == (binding{}) {
			return nil
		}
		if b.Owner.ID != owner || b.Path != path || !h.exists(b.Owner) {
			return errors.New("work pane or list mismatch")
		}
		live, err := h.panes()
		if err != nil {
			return err
		}
		if live[owner] != b.Owner {
			return errors.New("work pane missing")
		}
		if err := h.exclusive(*b, live); err != nil {
			return err
		}
		views := []struct {
			p    paneInfo
			mode string
		}{{b.Full, "full"}, {b.Strip, "strip"}}
		for _, v := range views {
			p := v.p
			if p.ID == "" {
				continue
			}
			if p.ID == owner || p.Workspace != b.Owner.Workspace || (p.Tab == b.Owner.Tab) != (v.mode == "strip") {
				return errors.New("unexpected view layout")
			}
			if v.mode == "full" {
				for _, q := range live {
					if q.Tab == p.Tab && q.ID != p.ID {
						return errors.New("full tab is shared")
					}
				}
			}
			if _, ok := live[p.ID]; ok {
				if err := h.checkView(p, v.mode, owner); err != nil {
					return err
				}
			}
		}
		for _, v := range views {
			if _, ok := live[v.p.ID]; !ok {
				continue
			}
			if err := h.checkView(v.p, v.mode, owner); err != nil {
				return err
			}
			// Closing the last pane removes its tab without targeting any newly added sibling.
			if _, err := h.command("pane", "close", v.p.ID); err != nil {
				return err
			}
		}
		after, err := h.panes()
		if err != nil {
			return err
		}
		if after[owner] != b.Owner || after[b.Full.ID].ID != "" || after[b.Strip.ID].ID != "" {
			return errors.New("could not confirm cleanup")
		}
		*b = binding{}
		return nil
	})
}
