package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unicode"
)

const (
	reset  = "\x1b[0m"
	faint  = "\x1b[2m"
	cyan   = "\x1b[36m"
	green  = "\x1b[32m"
	bold   = "\x1b[1m"
	strike = "\x1b[9m"
)

func terminalText(s string, width int) string {
	var out strings.Builder
	for _, r := range s {
		if unicode.IsSpace(r) {
			r = ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		cells := 1
		switch {
		case unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r):
			cells = 0
		case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul),
			r >= 0x3000 && r <= 0x303f, r >= 0xff01 && r <= 0xff60, r >= 0x1f300:
			cells = 2
		}
		if cells > width {
			break
		}
		out.WriteRune(r)
		width -= cells
	}
	return out.String()
}

func taskRow(t task, width int, selected bool) string {
	prefix := "  "
	if selected {
		prefix = cyan + "› " + reset
	}
	title := terminalText(t.ID+": "+t.Title, width-5)
	switch kind(t.Status) {
	case "done":
		return prefix + green + "✔ " + reset + faint + strike + title + reset
	case "active":
		return prefix + cyan + "◼ " + reset + bold + title + reset
	default:
		return prefix + "◻ " + title
	}
}

func splitTasks(tasks []task) (done, active, open []task) {
	for _, t := range tasks {
		switch kind(t.Status) {
		case "done":
			done = append(done, t)
		case "active":
			active = append(active, t)
		default:
			open = append(open, t)
		}
	}
	return
}

func countLine(done, active, open []task) string {
	return fmt.Sprintf("  %d tasks (%d done, %d in progress, %d open)", len(done)+len(active)+len(open), len(done), len(active), len(open))
}

func orderedTasks(b board) []task {
	done, active, open := splitTasks(b.Tasks)
	return append(append(done, active...), open...)
}

func fullView(b board, selected string, rows, cols int, notice string) []string {
	done, active, open := splitTasks(b.Tasks)
	tasks := orderedTasks(b)
	lines := []string{terminalText(countLine(done, active, open), cols)}
	if rows < 4 {
		return lines
	}
	available := rows - 4
	index := indexOf(tasks, selected)
	start := max(0, index-available+1)
	for i := start; i < min(len(tasks), start+available); i++ {
		lines = append(lines, taskRow(tasks[i], cols, tasks[i].ID == selected))
	}
	if index >= 0 {
		t := tasks[index]
		detail := "  " + t.ID + " · " + t.Status
		if t.WS != "" {
			detail += " · @" + t.WS
		}
		lines = append(lines, terminalText(detail, cols))
	}
	keys := "  j/k 選択 · Esc 作業ペイン"
	if b.Shared {
		keys += " · 1/2/3 状態 · u/d 並べ替え"
	} else {
		keys += " · 閲覧のみ"
	}
	lines = append(lines, faint+terminalText(keys, cols)+reset)
	if notice != "" {
		lines = append(lines, terminalText("  "+notice, cols))
	}
	return lines[:min(rows, len(lines))]
}

func stty(args ...string) ([]byte, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = os.Stdin
	return cmd.Output()
}

func terminalSize() (int, int) {
	out, err := stty("size")
	var rows, cols int
	if err == nil {
		_, _ = fmt.Fscan(bytes.NewReader(out), &rows, &cols)
	}
	if rows < 1 || cols < 1 {
		return 24, 80
	}
	return rows, cols
}

func initialBinding(h herdr, owner string) (binding, error) {
	for range 30 {
		file, err := h.ownerFile(owner)
		if err != nil {
			return binding{}, err
		}
		b, err := readBinding(file)
		if err == nil && b.Path != "" {
			return b, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return binding{}, errors.New("task board binding was not saved")
}

func runView(h herdr, owner string) (runErr error) {
	binding, err := initialBinding(h, owner)
	if err != nil {
		return err
	}
	saved, err := stty("-g")
	if err != nil {
		return errors.New("the task board view needs a terminal")
	}
	if _, err := stty("-icanon", "-echo", "min", "1", "time", "0"); err != nil {
		return err
	}
	defer func() {
		if _, err := stty(strings.TrimSpace(string(saved))); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("restore terminal settings: %w", err))
		}
	}()
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer fmt.Print("\x1b[?25h\x1b[?1049l")

	keys := make(chan byte)
	go func() {
		defer close(keys)
		var buf [1]byte
		for {
			if _, err := io.ReadFull(os.Stdin, buf[:]); err != nil {
				return
			}
			keys <- buf[0]
		}
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGWINCH, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	defer signal.Stop(signals)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	var selected, screen, notice string
	var b board
	var previous map[string]task
	reload := func() {
		rows, cols := terminalSize()
		var lines []string
		b, err = loadBoard(binding.Path)
		if err != nil {
			lines = []string{terminalText("  "+err.Error(), cols)}
		} else {
			seen := make(map[string]task, len(b.Tasks))
			for i := range b.Tasks {
				t := &b.Tasks[i]
				if old, ok := previous[t.ID]; ok && kind(t.Status) == "done" && t.CompletedAt.IsZero() {
					t.CompletedAt = old.CompletedAt
					if kind(old.Status) != "done" {
						t.CompletedAt = time.Now()
					}
				}
				seen[t.ID] = *t
			}
			previous = seen
		}
		if err == nil {
			tasks := orderedTasks(b)
			if indexOf(tasks, selected) < 0 && len(tasks) != 0 {
				selected = tasks[0].ID
				for _, task := range tasks {
					if kind(task.Status) == "active" {
						selected = task.ID
						break
					}
				}
			}
			lines = fullView(b, selected, rows, cols, notice)
		}
		next := strings.Join(lines, "\r\n")
		if next != screen {
			fmt.Print("\x1b[H\x1b[2J", next)
			screen = next
		}
	}
	reload()
	for {
		select {
		case sig := <-signals:
			if sig != syscall.SIGWINCH {
				return nil
			}
		case <-ticker.C:
		case key, ok := <-keys:
			if !ok {
				return nil
			}
			notice = ""
			var actionErr error
			selected, actionErr = boardInput(h, binding, b, selected, key)
			if actionErr != nil {
				notice = actionErr.Error()
			}
		}
		reload()
	}
}

func boardInput(h herdr, binding binding, b board, selected string, key byte) (string, error) {
	if key == 27 {
		return selected, h.focus(binding.Owner)
	}
	tasks := orderedTasks(b)
	index := indexOf(tasks, selected)
	if index < 0 {
		return selected, nil
	}
	switch key {
	case 'j':
		return tasks[min(index+1, len(tasks)-1)].ID, nil
	case 'k':
		return tasks[max(index-1, 0)].ID, nil
	case '1', '2', '3':
		status := []string{"queued", "implementing", "done"}[key-'1']
		return selected, setStatus(binding.Path, selected, status, false)
	case 'u':
		return selected, moveTask(binding.Path, selected, -1)
	case 'd':
		return selected, moveTask(binding.Path, selected, 1)
	}
	return selected, nil
}
