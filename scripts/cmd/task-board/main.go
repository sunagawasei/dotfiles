// Command task-board displays and updates a shared task list in Herdr.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const usage = `task-board init|share|attach --list FILE
task-board add --list FILE ID TITLE
task-board set [--if-open] --list FILE ID STATUS
task-board move --list FILE ID up|down
task-board edit --list FILE ID TITLE
task-board remove --list FILE ID
task-board list --list FILE [--json]
task-board sync --list FILE --if-revision REV [--from FILE|-] [--allow-empty]
task-board status [--pane ID] [--json]
task-board toggle|detach|visible [--pane ID]
task-board connect --pane ID --list FILE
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
	asJSON := flags.Bool("json", false, "print JSON")
	revision := flags.String("if-revision", "", "revision from list")
	from := flags.String("from", "-", "task input for sync")
	allowEmpty := flags.Bool("allow-empty", false, "let sync remove every task")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if command == "toggle" || command == "detach" || command == "visible" || command == "full" {
		return runHerdr(command, *pane)
	}
	if command == "status" && flags.NArg() == 0 {
		return runStatus(os.Stdout, *pane, *asJSON)
	}
	path, err := listPath(*file)
	if err != nil {
		return err
	}
	rest := flags.Args()
	expected, ok := map[string]int{"connect": 0, "init": 0, "share": 0, "attach": 0, "add": 2, "set": 2, "move": 2, "edit": 2, "remove": 1, "list": 0, "sync": 0}[command]
	if !ok || len(rest) != expected {
		return errors.New(usage)
	}
	switch command {
	case "connect":
		if *pane == "" {
			return errors.New("command requires --pane")
		}
		h, err := newHerdr()
		if err != nil {
			return err
		}
		return h.connect(*pane, path)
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
	case "edit":
		return updateBoard(path, func(b *board) (bool, error) {
			return b.editTask(rest[0], rest[1])
		})
	case "remove":
		return updateBoard(path, func(b *board) (bool, error) {
			return b.removeTask(rest[0])
		})
	case "list":
		return listTasks(os.Stdout, path, *asJSON)
	case "sync":
		if *revision == "" {
			return errors.New("sync requires --if-revision from list")
		}
		return syncList(path, *revision, *from, *allowEmpty)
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

func writableList(path string, b board) bool {
	return b.Shared && b.Session == "" && !autoList(listName(path))
}

func listTasks(out io.Writer, path string, asJSON bool) error {
	b, err := loadBoard(path)
	if err != nil {
		return err
	}
	if !writableList(path, b) {
		return errors.New("list supports shared lists only")
	}
	if asJSON {
		return json.NewEncoder(out).Encode(struct {
			Revision  string                       `json:"revision"`
			UpdatedAt string                       `json:"updated_at"`
			Tasks     []map[string]json.RawMessage `json:"tasks"`
		}{b.revision, stringField(b.fields, "updated_at"), b.entries()})
	}
	for _, t := range b.Tasks {
		if _, err := fmt.Fprintf(out, "%s\t%s\t%s\n", terminalText(t.ID, 200), terminalText(t.Status, 200), terminalText(t.Title, 200)); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(out, "revision: "+b.revision)
	return err
}

func syncList(path, revision, from string, allowEmpty bool) error {
	var raw []byte
	var err error
	if from == "-" {
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(from)
	}
	if err != nil {
		return err
	}
	entries, err := parseEntries(raw)
	if err != nil {
		return err
	}
	if len(entries) == 0 && !allowEmpty {
		return errors.New("sync would remove every task; pass --allow-empty")
	}
	return updateBoard(path, func(b *board) (bool, error) {
		if b.revision != revision {
			return false, errors.New("the list changed; run list again")
		}
		return b.syncTasks(entries)
	})
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "task-board:", err)
		os.Exit(1)
	}
}
