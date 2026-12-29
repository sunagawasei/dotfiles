package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	dailyInterval = 15 * time.Second
	footerRows    = 5
)

type footerEntry struct {
	Terminal string   `json:"terminal_id"`
	Lines    []string `json:"lines"`
}

// footerLines is plain text: Herdr picks the style from each line's leading mark.
func footerLines(b board) []string {
	groups := splitTasks(b.Tasks)
	lines := []string{strings.TrimSpace(countLine(groups))}
	row := func(mark string, t task) string { return terminalText(mark+" "+t.ID+": "+t.Title, 200) }
	var recent task
	for _, t := range groups.Done {
		if !t.CompletedAt.Before(recent.CompletedAt) {
			recent = t
		}
	}
	if recent.ID != "" {
		lines = append(lines, row("✔", recent))
	}
	// One row stays reserved for open work, so the next task is not hidden behind the rest.
	limit := footerRows - min(1, len(groups.Open))
	shown := 0
	for _, t := range groups.Active[:min(len(groups.Active), limit)] {
		lines = append(lines, row("◼", t))
		shown++
	}
	for _, t := range groups.Waiting[:min(len(groups.Waiting), limit-shown)] {
		if note := statusNote(t.Status); note != "" {
			t.Title += " (" + note + ")"
		}
		lines = append(lines, row("◷", t))
		shown++
	}
	for _, t := range groups.Open[:min(len(groups.Open), footerRows-shown)] {
		lines = append(lines, row("◻", t))
		shown++
	}
	if omitted := len(groups.Active) + len(groups.Waiting) + len(groups.Open) - shown; omitted > 0 {
		lines = append(lines, fmt.Sprintf("… +%d pending", omitted))
	}
	return lines
}

func (h herdr) footers() ([]footerEntry, error) {
	var listed struct{ Panes []paneInfo }
	if err := h.socketRequest("pane.list", map[string]string{}, &listed); err != nil {
		return nil, err
	}
	live := make(map[string]paneInfo, len(listed.Panes))
	for _, p := range listed.Panes {
		live[p.Terminal] = p
	}
	entries, err := os.ReadDir(h.state)
	if err != nil {
		return nil, err
	}
	result := []footerEntry{}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := readBinding(filepath.Join(h.state, e.Name()))
		if err != nil || b.Path == "" || b.Owner.Terminal == "" {
			continue
		}
		if _, ok := live[b.Owner.Terminal]; !ok {
			continue
		}
		list, err := loadBoard(b.Path)
		if err != nil {
			continue
		}
		result = append(result, footerEntry{Terminal: b.Owner.Terminal, Lines: footerLines(list)})
		if isDailyBoard(b.Path) {
			h.throttledDaily(b, dailySummary(list))
		}
	}
	return result, nil
}

func (h herdr) throttledDaily(b binding, counts string) {
	file := filepath.Join(h.state, "footer.daily")
	if info, err := os.Stat(file); err == nil && time.Since(info.ModTime()) < dailyInterval {
		if last, err := os.ReadFile(file); err == nil && string(last) == counts {
			return
		}
	}
	h.reportDaily(b, counts)
	_ = os.WriteFile(file, []byte(counts), 0600)
}

func runFooter() error {
	h, err := newHerdr()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(h.state, 0700); err != nil {
		return err
	}
	result, err := h.footers()
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
