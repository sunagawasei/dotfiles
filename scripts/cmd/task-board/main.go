// Command task-board displays and updates a shared task list in Herdr or Rex.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

const usage = `task-board init|share|attach --list FILE
task-board add --list FILE ID TITLE
task-board set [--if-open] --list FILE ID STATUS
task-board move --list FILE ID up|down
task-board toggle|detach|visible [--pane ID]
task-board connect|wrapup --pane ID --list FILE
task-board rex [--pane BLOCK]
task-board footer
task-board worklog`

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

func run(args []string) (err error) {
	if len(args) == 0 {
		return errors.New(usage)
	}
	command := args[0]
	if command == "footer" && len(args) == 1 {
		return runFooter()
	}
	if command == "worklog" && len(args) == 1 {
		return clockPopup()
	}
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
	block := rexBlock(*pane)
	if command == "rex" && *file != "" {
		path, err := listPath(*file)
		if err != nil {
			return err
		}
		if len(flags.Args()) != 0 {
			return errors.New(usage)
		}
		return runRex("rex", block, path, nil)
	}
	if command == "rex" || (block != "" && (command == "visible" || command == "detach")) {
		return runRex(command, block, "", flags.Args())
	}
	if command == "toggle" || command == "detach" || command == "visible" || command == "full" {
		if block != "" {
			return errors.New("一覧は Rex で ⌘J を押して開いてください")
		}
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
	if block != "" {
		switch command {
		case "attach", "connect", "wrapup":
			return runRex(command, block, path, nil)
		case "add", "set", "move":
			defer func() {
				if err == nil {
					if e := runRex("refresh", block, path, nil); e != nil {
						fmt.Fprintln(os.Stderr, "task-board: saved, but Rex refresh failed:", e)
					}
				}
			}()
		}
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
		return updateBoard(path, func(b *board) (bool, error) {
			return b.addTask(rest[0], rest[1])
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
		if _, err := loadBoard(path); err != nil {
			return err
		}
		return attach(path, ownerPane(*pane))
	}
	return errors.New(usage)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "task-board:", err)
		os.Exit(1)
	}
}
