// Command task-board displays and updates a shared task list in Herdr.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const usage = `task-board init|share|attach --list FILE
task-board add --list FILE ID TITLE
task-board set [--if-open] --list FILE ID STATUS
task-board move --list FILE ID up|down
task-board toggle|detach|visible [--pane ID]
task-board connect|wrapup --pane ID --list FILE`

func inTasksDir(dir string) bool {
	return filepath.Base(dir) == "tasks" && filepath.Base(filepath.Dir(dir)) == ".claude"
}

func listPath(path string) (string, error) {
	if path == "" {
		return "", errors.New("--list is required")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir, name := filepath.Split(absolute)
	if filepath.Ext(name) != ".json" || !inTasksDir(filepath.Clean(dir)) {
		return "", errors.New("choose a .claude/tasks/*.json file")
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if errors.Is(err, os.ErrNotExist) {
		canonicalDir, dirErr := filepath.EvalSymlinks(filepath.Clean(dir))
		if dirErr == nil {
			if !inTasksDir(canonicalDir) {
				return "", errors.New("the resolved list is outside .claude/tasks")
			}
			return filepath.Join(canonicalDir, name), nil
		}
		return absolute, nil
	}
	if err != nil {
		return "", err
	}
	if !inTasksDir(filepath.Dir(resolved)) || filepath.Ext(resolved) != ".json" {
		return "", errors.New("the resolved list is outside .claude/tasks")
	}
	return resolved, nil
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	command := args[0]
	if command == "help" || command == "--help" || command == "-h" {
		fmt.Println(usage)
		return nil
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	file := flags.String("list", "", "task list file")
	pane := flags.String("pane", "", "owner pane")
	ifOpen := flags.Bool("if-open", false, "preserve completed tasks")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if command == "toggle" || command == "detach" || command == "visible" || command == "strip" || command == "full" {
		return runHerdr(command, *pane)
	}
	path, err := listPath(*file)
	if err != nil {
		return err
	}
	rest := flags.Args()
	expected, ok := map[string]int{"connect": 0, "wrapup": 0, "init": 0, "share": 0, "attach": 0, "add": 2, "set": 2, "move": 2}[command]
	if !ok || len(rest) != expected {
		return errors.New(usage)
	}
	switch command {
	case "connect", "wrapup":
		if *pane == "" {
			return errors.New("command requires --pane")
		}
		h, err := newHerdr()
		if err != nil {
			return err
		}
		if command == "connect" {
			return h.connect(*pane, path)
		}
		return h.wrapup(*pane, path)
	case "init":
		if autoList(listName(path)) {
			return errors.New("auto lists are reserved for Claude Code sessions")
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		canonical, err := listPath(path)
		if err != nil {
			return err
		}
		return withLock(canonical+".lock", func() error {
			if _, err := os.Lstat(canonical); err == nil {
				return fmt.Errorf("list already exists: %s", canonical)
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
			return (board{fields: emptyFields()}).save(canonical)
		})
	case "share":
		return withLock(path+".lock", func() error {
			b, err := loadBoard(path)
			if err != nil {
				return err
			}
			if autoList(listName(path)) || b.Session != "" {
				return errors.New("session-owned lists stay private; create a new shared list")
			}
			if b.Shared {
				return nil
			}
			return b.save(path)
		})
	case "add":
		if strings.TrimSpace(rest[0]) == "" || strings.TrimSpace(rest[1]) == "" {
			return errors.New("task ID and title must not be empty")
		}
		return updateBoard(path, func(b *board) (bool, error) {
			if indexOf(b.Tasks, rest[0]) != -1 {
				return false, fmt.Errorf("task %q already exists", rest[0])
			}
			fields := emptyFields()
			put(fields, "id", rest[0])
			put(fields, "title", rest[1])
			b.Tasks = append(b.Tasks, task{ID: rest[0], Title: rest[1], Status: "queued", fields: fields})
			return true, nil
		})
	case "set":
		return setStatus(path, rest[0], rest[1], *ifOpen)
	case "move":
		switch rest[1] {
		case "up":
			return moveTask(path, rest[0], -1)
		case "down":
			return moveTask(path, rest[0], 1)
		default:
			return errors.New("move direction must be up or down")
		}
	case "attach":
		b, err := loadBoard(path)
		if err != nil {
			return err
		}
		return attach(path, ownerPane(*pane), stripRows(b))
	}
	return errors.New(usage)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "task-board:", err)
		os.Exit(1)
	}
}
