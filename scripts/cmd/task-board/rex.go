package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func rexBlock(pane string) string {
	if pane != "" {
		if strings.HasPrefix(pane, "block:") {
			return pane
		}
		return ""
	}
	if os.Getenv("HERDR_ENV") == "1" || ownerPane("") != "" {
		return ""
	}
	return os.Getenv("REX_BLOCK")
}

func rexCommand(out any, args ...string) error {
	bin := "rex"
	if dir := os.Getenv("REX_BIN_DIR"); dir != "" {
		bin = filepath.Join(dir, "rex")
	} else if home, err := os.UserHomeDir(); err == nil {
		if local := filepath.Join(home, ".local", "bin", "rex"); fileExists(local) {
			bin = local
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, append([]string{"--autostart=false"}, args...)...)
	// 呼び出し元のセッションに制限せず、必ず完全な ID で対象を指定する。
	cmd.Env = append(os.Environ(), "REX_BLOCK=")
	raw, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return fmt.Errorf("rex %s: %w: %s", args[0], err, strings.TrimSpace(string(exit.Stderr)))
		}
		return err
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(raw, out)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

type rexBinding struct{ Path, Original, Label string }

type rexItem struct {
	Mark   string `json:"mark"`
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Open   bool   `json:"open"`
}

type rexView struct {
	Summary  string    `json:"summary"`
	Revision string    `json:"revision"`
	Tasks    []rexItem `json:"tasks"`
}

func boardView(path string, b board) rexView {
	done, active, open := splitTasks(b.Tasks)
	rows := append(append(active, open...), done...)
	v := rexView{Tasks: make([]rexItem, 0, len(rows))}
	for _, t := range rows {
		state := kind(t.Status)
		mark := "[ ]"
		switch {
		case state == "done":
			mark = "[x]"
		case state == "active":
			mark = "[>]"
		case statusWord(t.Status) == "waiting":
			mark = "[~]"
		}
		v.Tasks = append(v.Tasks, rexItem{
			Mark: mark, ID: t.ID, Title: terminalText(t.Title, 160),
			Status: terminalText(t.Status, 100), Open: state == "open",
		})
	}
	title := "done"
	switch {
	case len(rows) == 0:
		title = "empty"
	case len(active)+len(open) > 0:
		title = v.Tasks[0].Mark + " " + rows[0].Title
	}
	label := []rune(terminalText(title, 60))
	v.Summary = fmt.Sprintf("[%d/%d] %s", len(done), len(rows), string(label[:min(80, len(label))]))
	raw, _ := json.Marshal(b.Tasks)
	v.Revision = fmt.Sprintf("%x", sha256.Sum256(append([]byte(path+"\x00"), raw...)))
	return v
}

func editRex(path string, args []string) error {
	if len(args) != 3 {
		return errors.New("expected revision, task ID and action")
	}
	return updateBoard(path, func(b *board) (bool, error) {
		if boardView(path, *b).Revision != args[0] {
			return false, errors.New("一覧が更新されました。⌘J で開き直してください")
		}
		if args[1] == "" {
			for n := len(b.Tasks) + 1; ; n++ {
				id := fmt.Sprintf("T%d", n)
				if indexOf(b.Tasks, id) < 0 {
					return b.addTask(id, args[2])
				}
			}
		}
		switch args[2] {
		case "up":
			return b.moveTask(args[1], -1)
		case "down":
			return b.moveTask(args[1], 1)
		default:
			return b.setStatus(args[1], args[2], false)
		}
	})
}

var rexID = regexp.MustCompile("^(block|window):[0-9a-f-]{36}$")

func runRex(command, block, path string, args []string) error {
	if !strings.HasPrefix(block, "block:") || !rexID.MatchString(block) {
		return errors.New("有効な Rex のペイン ID が必要です")
	}
	var info struct {
		Block struct {
			Window string `json:"window_id"`
			ID     string `json:"block_id"`
		}
	}
	if err := rexCommand(&info, "block", "inspect", block, "--json"); err != nil {
		return err
	}
	w := info.Block.Window
	if info.Block.ID != block || !strings.HasPrefix(w, "window:") || !rexID.MatchString(w) {
		return errors.New("対象の Rex タブを特定できません")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".local", "state", "task-board", "rex")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file := filepath.Join(dir, strings.TrimPrefix(w, "window:")+".json")
	return withLock(file+".lock", func() error {
		var link rexBinding
		raw, err := os.ReadFile(file)
		if errors.Is(err, os.ErrNotExist) {
			switch command {
			case "rex":
				if len(args) > 0 {
					return errors.New("一覧の接続が解除されました")
				}
				if path == "" {
					return json.NewEncoder(os.Stdout).Encode(map[string]bool{"unbound": true})
				}
				link.Path = path
			case "attach", "connect":
				link.Path = path
			case "refresh", "wrapup":
				return nil
			default:
				return errors.New("このタブに一覧がありません。rex-task-board attach --list FILE で接続してください")
			}
		} else if err != nil {
			return err
		} else if err := json.Unmarshal(raw, &link); err != nil {
			return err
		}
		if path != "" && path != link.Path {
			if command == "refresh" {
				return nil
			}
			return errors.New("別のタスク一覧が接続されています")
		}
		if command == "visible" {
			fmt.Println(link.Path)
			return nil
		}
		var current struct {
			Label string `json:"label"`
		}
		if err := rexCommand(&current, "window", "inspect", w, "--json"); err != nil {
			return err
		}
		rename := func(label string) error { return rexCommand(nil, "window", "rename", "--", w, label) }
		if command == "detach" || command == "wrapup" {
			if current.Label == link.Label {
				if err := rename(link.Original); err != nil {
					return err
				}
			}
			return os.Remove(file)
		}
		canonical, err := listPath(link.Path)
		if err != nil {
			return err
		}
		if canonical != link.Path {
			return errors.New("一覧の参照先が変更されました")
		}
		if len(args) > 0 {
			if err := editRex(link.Path, args); err != nil {
				return err
			}
		}
		b, err := loadBoard(link.Path)
		if err != nil {
			return err
		}
		if !b.Shared || b.Session != "" || autoList(listName(link.Path)) {
			return errors.New("共有タスク一覧を指定してください")
		}
		v := boardView(link.Path, b)
		if current.Label != link.Label {
			link.Original = current.Label
		}
		if current.Label != v.Summary || link.Label != v.Summary {
			link.Label = v.Summary
			if err := writeJSON(file, link, 0600); err != nil {
				return err
			}
			if err := rename(v.Summary); err != nil {
				return err
			}
		}
		if command == "rex" {
			return json.NewEncoder(os.Stdout).Encode(v)
		}
		return nil
	})
}
