package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const dailyInterval = 15 * time.Second

type footerEntry struct {
	Terminal string   `json:"terminal_id"`
	Lines    []string `json:"lines"`
}

// footerLines is plain text: Herdr picks the style from each line's leading mark.
func footerLines(b board) []string {
	done, active, open := splitTasks(b.Tasks)
	lines := []string{strings.TrimSpace(countLine(done, active, open))}
	row := func(mark string, t task) string { return terminalText(mark+" "+t.ID+": "+t.Title, 200) }
	var recent task
	for _, t := range done {
		if !t.CompletedAt.Before(recent.CompletedAt) {
			recent = t
		}
	}
	if recent.ID != "" {
		lines = append(lines, row("✔", recent))
	}
	remaining := append(active, open...)
	visible := min(len(remaining), 5)
	for i, t := range remaining[:visible] {
		mark := "◻"
		if i < len(active) {
			mark = "◼"
		}
		lines = append(lines, row(mark, t))
	}
	if omitted := len(remaining) - visible; omitted > 0 {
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
