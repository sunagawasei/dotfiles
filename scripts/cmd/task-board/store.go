package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf16"
)

type task struct {
	ID          string
	Title       string
	Status      string
	WS          string
	CompletedAt time.Time
	fields      map[string]json.RawMessage
}

type board struct {
	Shared   bool
	Session  string
	Tasks    []task
	fields   map[string]json.RawMessage
	revision string // hash of the file as loaded
}

func emptyFields() map[string]json.RawMessage {
	return make(map[string]json.RawMessage)
}

func stringField(fields map[string]json.RawMessage, key string) string {
	var value string
	_ = json.Unmarshal(fields[key], &value)
	return value
}

func put(fields map[string]json.RawMessage, key, value string) {
	fields[key], _ = json.Marshal(value)
}

func statusWord(status string) string {
	if end := strings.IndexFunc(status, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune("(（:：", r)
	}); end >= 0 {
		return status[:end]
	}
	return status
}

func kind(status string) string {
	switch statusWord(status) {
	case "done", "merged":
		return "done"
	case "implementing", "fixing", "running":
		return "active"
	case "waiting":
		return "waiting"
	default:
		return "open"
	}
}

// statusNote returns the reason written after the status word, without its one outer pair of parentheses.
func statusNote(status string) string {
	note := strings.TrimLeft(strings.TrimPrefix(status, statusWord(status)), " \t:：")
	note = strings.TrimSpace(note)
	runes := []rune(note)
	if len(runes) < 2 || !strings.ContainsRune("(（", runes[0]) || !strings.ContainsRune(")）", runes[len(runes)-1]) {
		return note
	}
	depth := 0
	for i, r := range runes {
		switch r {
		case '(', '（':
			depth++
		case ')', '）':
			depth--
			if depth == 0 && i != len(runes)-1 {
				return note
			}
		}
	}
	return strings.TrimSpace(string(runes[1 : len(runes)-1]))
}

func loadBoard(path string) (board, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return board{}, err
	}
	b := board{revision: fmt.Sprintf("%x", sha256.Sum256(raw))}
	if err := json.Unmarshal(raw, &b.fields); err != nil {
		return b, err
	}
	b.Shared = bytes.Equal(b.fields["task_board_shared"], []byte("true"))
	b.Session = stringField(b.fields, "session")
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(b.fields["tasks"], &entries); err != nil || entries == nil {
		return b, errors.New("tasks must be an array")
	}
	ids := make(map[string]bool, len(entries))
	for _, fields := range entries {
		id := stringField(fields, "id")
		if id == "" || ids[id] {
			return b, fmt.Errorf("missing or duplicate task ID %q", id)
		}
		ids[id] = true
		completedAt, _ := time.Parse(time.RFC3339Nano, stringField(fields, "completed_at"))
		b.Tasks = append(b.Tasks, task{
			ID: id, Title: stringField(fields, "title"), Status: stringField(fields, "status"),
			WS: stringField(fields, "ws"), CompletedAt: completedAt, fields: fields,
		})
	}
	if !b.Shared {
		b.readLegacyOverlays(path)
	}
	return b, nil
}

func listName(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".json")
}

func autoList(name string) bool {
	if name == "auto" {
		return true
	}
	suffix, ok := strings.CutPrefix(name, "auto.")
	return ok && len(suffix) == 8 && strings.Trim(suffix, "0123456789abcdef") == ""
}

// Match the existing Claude mod's cyrb53 filename, including UTF-16 input.
func overlayFile(name, id string) string {
	h1, h2 := uint32(0xdeadbeef), uint32(0x41c6ce57)
	for _, unit := range utf16.Encode([]rune(name + "\x00" + id)) {
		h1 = (h1 ^ uint32(unit)) * 2654435761
		h2 = (h2 ^ uint32(unit)) * 1597334677
	}
	h1 = (h1^(h1>>16))*2246822507 ^ (h2^(h2>>13))*3266489909
	h2 = (h2^(h2>>16))*2246822507 ^ (h1^(h1>>13))*3266489909
	return fmt.Sprintf("%014x.json", uint64(h2&2097151)<<32|uint64(h1))
}

func (b *board) readLegacyOverlays(path string) {
	name := listName(path)
	if autoList(name) {
		return
	}
	dir := filepath.Join(filepath.Dir(filepath.Dir(path)), "task-board", "overlay")
	for i := range b.Tasks {
		t := &b.Tasks[i]
		raw, err := os.ReadFile(filepath.Join(dir, overlayFile(name, t.ID)))
		if err != nil {
			continue
		}
		var o struct{ List, ID, Prev, Status, At string }
		if json.Unmarshal(raw, &o) == nil && o.List == name && o.ID == t.ID && o.Prev == t.Status && o.Status != "" {
			if kind(t.Status) != "done" && kind(o.Status) == "done" {
				t.CompletedAt, _ = time.Parse(time.RFC3339Nano, o.At)
			}
			t.Status = o.Status
		}
	}
}

// entries writes each task's typed values back into its fields, which keep unknown keys.
func (b board) entries() []map[string]json.RawMessage {
	entries := make([]map[string]json.RawMessage, 0, len(b.Tasks))
	for _, t := range b.Tasks {
		put(t.fields, "id", t.ID)
		put(t.fields, "title", t.Title)
		put(t.fields, "status", t.Status)
		if t.CompletedAt.IsZero() || kind(t.Status) != "done" {
			delete(t.fields, "completed_at")
		} else {
			put(t.fields, "completed_at", t.CompletedAt.Format(time.RFC3339Nano))
		}
		entries = append(entries, t.fields)
	}
	return entries
}

func (b board) save(path string) error {
	b.fields["tasks"], _ = json.Marshal(b.entries())
	b.fields["task_board_shared"] = json.RawMessage("true")
	put(b.fields, "updated_at", time.Now().UTC().Format(time.RFC3339Nano))
	return writeJSON(path, b.fields, 0644)
}

func writeJSON(path string, value any, mode os.FileMode) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".task-board-")
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
		_ = os.Remove(f.Name())
	}()
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := f.Chmod(mode); err != nil {
		return err
	}
	if _, err := f.Write(append(raw, '\n')); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func withLock(path string, fn func() error) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return err
		}
		break
	}
	return fn()
}

func updateBoard(path string, change func(*board) (bool, error)) error {
	return withLock(path+".lock", func() error {
		b, err := loadBoard(path)
		if err != nil {
			return err
		}
		if !b.Shared || b.Session != "" || autoList(listName(path)) {
			return errors.New("only shared lists are writable; use task-board share on a hand-written shared list")
		}
		changed, err := change(&b)
		if err != nil || !changed {
			return err
		}
		return b.save(path)
	})
}

func indexOf(tasks []task, id string) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func setStatus(path, id, status string, ifOpen bool) error {
	return updateBoard(path, func(b *board) (bool, error) { return b.setStatus(id, status, ifOpen) })
}

func (b *board) addTask(id, title string) (bool, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(title) == "" {
		return false, errors.New("task ID and title must not be empty")
	}
	if indexOf(b.Tasks, id) != -1 {
		return false, fmt.Errorf("task %q already exists", id)
	}
	fields := emptyFields()
	put(fields, "id", id)
	put(fields, "title", title)
	b.Tasks = append(b.Tasks, task{ID: id, Title: title, Status: "queued", fields: fields})
	return true, nil
}

func checkStatus(status string) error {
	switch statusWord(status) {
	case "queued", "waiting", "implementing", "fixing", "running", "done", "merged":
		return nil
	}
	return fmt.Errorf("unknown task status %q", status)
}

func (b *board) editTask(id, title string) (bool, error) {
	if strings.TrimSpace(title) == "" {
		return false, errors.New("task title must not be empty")
	}
	i := indexOf(b.Tasks, id)
	if i < 0 {
		return false, fmt.Errorf("task %q not found", id)
	}
	if b.Tasks[i].Title == title {
		return false, nil
	}
	b.Tasks[i].Title = title
	return true, nil
}

func (b *board) removeTask(id string) (bool, error) {
	i := indexOf(b.Tasks, id)
	if i < 0 {
		return false, fmt.Errorf("task %q not found", id)
	}
	b.Tasks = slices.Delete(b.Tasks, i, i+1)
	return true, nil
}

// parseEntries accepts the output of `list --json` or a bare task array.
func parseEntries(raw []byte) ([]map[string]json.RawMessage, error) {
	var entries []map[string]json.RawMessage
	if json.Unmarshal(raw, &entries) == nil && entries != nil {
		return entries, nil
	}
	var doc struct {
		Tasks []map[string]json.RawMessage `json:"tasks"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil || doc.Tasks == nil {
		return nil, errors.New("input must be a task array or an object with a tasks array")
	}
	return doc.Tasks, nil
}

// syncTasks replaces the list with entries, keeping what an existing ID already recorded.
func (b *board) syncTasks(entries []map[string]json.RawMessage) (bool, error) {
	before, err := json.Marshal(b.entries())
	if err != nil {
		return false, err
	}
	tasks := make([]task, 0, len(entries))
	for _, input := range entries {
		id := stringField(input, "id")
		if strings.TrimSpace(id) == "" || indexOf(tasks, id) != -1 {
			return false, fmt.Errorf("missing or duplicate task ID %q", id)
		}
		t := task{ID: id, Status: "queued", fields: emptyFields()}
		i := indexOf(b.Tasks, id)
		if i >= 0 {
			t = b.Tasks[i]
			t.fields = maps.Clone(t.fields)
		}
		maps.Copy(t.fields, input)
		if _, ok := input["title"]; ok {
			t.Title = stringField(input, "title")
		}
		if strings.TrimSpace(t.Title) == "" {
			return false, fmt.Errorf("task %q needs a title", id)
		}
		wasDone := i >= 0 && kind(t.Status) == "done"
		if _, ok := input["status"]; ok {
			t.Status = stringField(input, "status")
			// A stored status this version does not know may be sent back unchanged.
			if i < 0 || t.Status != b.Tasks[i].Status {
				if err := checkStatus(t.Status); err != nil {
					return false, err
				}
			}
		}
		if i < 0 {
			t.CompletedAt, _ = time.Parse(time.RFC3339Nano, stringField(input, "completed_at"))
		}
		if !wasDone && kind(t.Status) == "done" && t.CompletedAt.IsZero() {
			t.CompletedAt = time.Now().UTC()
		}
		if kind(t.Status) != "done" {
			t.CompletedAt = time.Time{}
		}
		tasks = append(tasks, t)
	}
	b.Tasks = tasks
	after, err := json.Marshal(b.entries())
	if err != nil {
		return false, err
	}
	return !bytes.Equal(before, after), nil
}

func (b *board) setStatus(id, status string, ifOpen bool) (bool, error) {
	if err := checkStatus(status); err != nil {
		return false, err
	}
	i := indexOf(b.Tasks, id)
	if i < 0 {
		return false, fmt.Errorf("task %q not found", id)
	}
	t := &b.Tasks[i]
	if t.Status == status || (ifOpen && kind(t.Status) == "done") {
		return false, nil
	}
	if kind(t.Status) != "done" && kind(status) == "done" {
		t.CompletedAt = time.Now().UTC()
	}
	t.Status = status
	return true, nil
}

func moveTask(path, id string, step int) error {
	return updateBoard(path, func(b *board) (bool, error) { return b.moveTask(id, step) })
}

func (b *board) moveTask(id string, step int) (bool, error) {
	i := indexOf(b.Tasks, id)
	if i < 0 {
		return false, fmt.Errorf("task %q not found", id)
	}
	group := kind(b.Tasks[i].Status)
	if group != "open" && group != "waiting" {
		return false, errors.New("only open or waiting tasks can be reordered")
	}
	for j := i + step; j >= 0 && j < len(b.Tasks); j += step {
		if kind(b.Tasks[j].Status) == group {
			b.Tasks[i], b.Tasks[j] = b.Tasks[j], b.Tasks[i]
			return true, nil
		}
	}
	return false, nil
}
