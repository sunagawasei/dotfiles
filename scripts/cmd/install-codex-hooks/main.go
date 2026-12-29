// install-codex-hooks merges codex/hooks.public.json into $CODEX_HOME/hooks.json.
// Project-level .codex/hooks.json (e.g. agmsg) is untouched.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const herdrTaskLabelCmd = "~/.config/claude/hooks/herdr-task-label"

const herdrTitleCmd = "~/.config/claude/hooks/herdr-title --workspace-only"
const nvimContextCmd = "~/.config/codex/bin/nvim-context"
const taskBoardStartCmd = "~/.config/claude/hooks/task-board-start"

var managedHooks = []struct {
	event   string
	command string
}{
	{"SessionStart", herdrTaskLabelCmd},
	{"Stop", herdrTaskLabelCmd},
	{"UserPromptSubmit", herdrTitleCmd},
	{"UserPromptSubmit", nvimContextCmd},
	{"UserPromptSubmit", taskBoardStartCmd},
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "install-codex-hooks:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	repoRoot, err := gitTopLevel()
	if err != nil {
		return err
	}
	publicPath := filepath.Join(repoRoot, "codex", "hooks.public.json")
	if len(args) == 1 {
		publicPath = args[0]
	} else if len(args) > 1 {
		return errors.New("usage: install-codex-hooks [hooks.public.json]")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	codexHome, fromEnv := resolveCodexHome(home)
	if !fromEnv {
		fmt.Fprintf(os.Stderr, "install-codex-hooks: CODEX_HOME 未設定のため Codex CLI と同じ %s を使用します\n", codexHome)
	}
	dest := filepath.Join(codexHome, "hooks.json")
	writePath, err := hooksJSONWritePath(dest)
	if err != nil {
		return fmt.Errorf("%s: %w", dest, err)
	}

	pubRaw, err := os.ReadFile(publicPath)
	if err != nil {
		return err
	}
	pubHooks, err := hooksSection(pubRaw)
	if err != nil {
		return fmt.Errorf("%s: %w", publicPath, err)
	}

	root := map[string]json.RawMessage{}
	if raw, err := os.ReadFile(writePath); err == nil {
		if err := json.Unmarshal(raw, &root); err != nil {
			return fmt.Errorf("%s: %w", dest, err)
		}
		if root == nil {
			return fmt.Errorf("%s: expected a JSON object", dest)
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	mergedHooks, err := mergeHooks(root["hooks"], pubHooks)
	if err != nil {
		return err
	}
	root["hooks"], err = json.Marshal(mergedHooks)
	if err != nil {
		return err
	}

	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	if err := os.MkdirAll(codexHome, 0o755); err != nil {
		return err
	}
	return atomicWriteFile(writePath, out)
}

func hooksSection(raw []byte) (map[string]json.RawMessage, error) {
	var doc struct {
		Hooks json.RawMessage `json:"hooks"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if len(doc.Hooks) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	out := map[string]json.RawMessage{}
	if err := json.Unmarshal(doc.Hooks, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func mergeHooks(existing json.RawMessage, pub map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	merged := map[string]json.RawMessage{}
	if len(existing) > 0 {
		if err := json.Unmarshal(existing, &merged); err != nil {
			return nil, err
		}
	}
	if merged == nil {
		merged = map[string]json.RawMessage{}
	}
	for _, hook := range managedHooks {
		event := hook.event
		incoming, ok := pub[event]
		if !ok {
			return nil, fmt.Errorf("template is missing hooks.%s", event)
		}
		groups, err := syncHerdrFromTemplate(merged[event], incoming, hook.command)
		if err != nil {
			return nil, fmt.Errorf("hooks.%s: %w", event, err)
		}
		merged[event] = groups
	}
	return merged, nil
}

func resolveCodexHome(home string) (codexHome string, fromEnv bool) {
	if h := os.Getenv("CODEX_HOME"); h != "" {
		return h, true
	}
	return filepath.Join(home, ".codex"), false
}

func hookCommand(hook json.RawMessage) string {
	var h struct {
		Command string `json:"command"`
	}
	_ = json.Unmarshal(hook, &h)
	return strings.TrimSpace(h.Command)
}

type matcherGroup struct {
	Matcher string            `json:"matcher"`
	Hooks   []json.RawMessage `json:"hooks"`
}

func syncHerdrFromTemplate(existing, incoming json.RawMessage, managedCommand string) (json.RawMessage, error) {
	var templateGroups []json.RawMessage
	if err := json.Unmarshal(incoming, &templateGroups); err != nil {
		return nil, err
	}
	var templateGroup, templateHook json.RawMessage
	for _, raw := range templateGroups {
		var group matcherGroup
		if err := json.Unmarshal(raw, &group); err != nil {
			return nil, err
		}
		if group.Matcher != "" || len(group.Hooks) != 1 || hookCommand(group.Hooks[0]) != managedCommand {
			continue
		}
		var command struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(group.Hooks[0], &command); err != nil {
			return nil, err
		}
		if command.Type != "command" || templateHook != nil {
			return nil, fmt.Errorf("template must have one command hook for %q", managedCommand)
		}
		templateGroup, templateHook = raw, group.Hooks[0]
	}
	if templateHook == nil {
		return nil, fmt.Errorf("template must run %q", managedCommand)
	}
	var groups []json.RawMessage
	if len(existing) > 0 {
		if err := json.Unmarshal(existing, &groups); err != nil {
			return nil, err
		}
	}
	result := make([]json.RawMessage, 0, len(groups)+1)
	installed := false
	for _, raw := range groups {
		var group matcherGroup
		if err := json.Unmarshal(raw, &group); err != nil {
			return nil, err
		}
		other := make([]json.RawMessage, 0, len(group.Hooks))
		firstManaged := -1
		for _, hook := range group.Hooks {
			if hookCommand(hook) != managedCommand {
				other = append(other, hook)
			} else if firstManaged == -1 {
				firstManaged = len(other)
			}
		}
		if firstManaged == -1 {
			result = append(result, raw)
			continue
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return nil, err
		}
		// Keep a mixed group's matcher so its other hooks run on the same events.
		if !installed && (group.Matcher == "" || len(other) == 0) {
			other = slices.Insert(other, firstManaged, templateHook)
			fields["matcher"] = json.RawMessage(`""`)
			installed = true
		}
		hooks, err := json.Marshal(other)
		if err != nil {
			return nil, err
		}
		fields["hooks"] = hooks
		updated, err := json.Marshal(fields)
		if err != nil {
			return nil, err
		}
		result = append(result, updated)
	}
	if !installed {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(templateGroup, &fields); err != nil {
			return nil, err
		}
		fields["matcher"] = json.RawMessage(`""`)
		raw, err := json.Marshal(fields)
		if err != nil {
			return nil, err
		}
		result = append(result, raw)
	}
	return json.Marshal(result)
}

func hooksJSONWritePath(path string) (string, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return path, nil
		}
		return "", err
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		return path, nil
	}
	return filepath.EvalSymlinks(path)
}
func atomicWriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	perm := os.FileMode(0o600)
	if st, err := os.Stat(path); err == nil {
		perm = st.Mode().Perm()
	}
	f, err := os.CreateTemp(dir, ".hooks.json.*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func gitTopLevel() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err == nil {
		root := strings.TrimSpace(string(out))
		if _, err := os.Stat(filepath.Join(root, "codex", "hooks.public.json")); err == nil {
			return root, nil
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(wd, "codex", "hooks.public.json")); err == nil {
			return wd, nil
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			break
		}
		wd = parent
	}
	return "", errors.New("codex/hooks.public.json を含む repo root が見つかりません")
}
