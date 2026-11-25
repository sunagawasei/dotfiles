package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

type pane struct {
	ID        string `json:"pane_id"`
	Workspace string `json:"workspace_id"`
}

func main() {
	var input struct {
		Event string `json:"hook_event_name"`
	}
	if json.NewDecoder(os.Stdin).Decode(&input) != nil || input.Event != "UserPromptSubmit" {
		return
	}
	if path := activeFile(); path != "" {
		output := map[string]map[string]string{
			"hookSpecificOutput": {
				"hookEventName":     "UserPromptSubmit",
				"additionalContext": fmt.Sprintf("Active file in Neovim in this Herdr workspace: %q", path),
			},
		}
		_ = json.NewEncoder(os.Stdout).Encode(output)
	}
}

func activeFile() string {
	workspace, server := os.Getenv("HERDR_WORKSPACE_ID"), os.Getenv("HERDR_SOCKET_PATH")
	if workspace == "" || server == "" || os.Getenv("HERDR_PANE_ID") == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	var caller struct {
		Result struct {
			Pane pane `json:"pane"`
		} `json:"result"`
	}
	if !readJSON(ctx, &caller, "herdr", "pane", "current", "--current") || caller.Result.Pane.Workspace != workspace {
		return ""
	}
	dir := fmt.Sprintf("/tmp/codex-nvim-%d", os.Getuid())
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
		return ""
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); !ok || stat.Uid != uint32(os.Getuid()) {
		return ""
	}
	digest := sha256.Sum256([]byte(server + "\n" + workspace))
	socket := filepath.Join(dir, fmt.Sprintf("%x.sock", digest[:12]))
	if stat, err := os.Lstat(socket); err != nil || stat.Mode()&os.ModeSocket == 0 {
		return ""
	}
	var editor struct {
		Path string `json:"path"`
		Pane string `json:"pane"`
	}
	if !readJSON(ctx, &editor, "nvim", "--server", socket, "--remote-expr", "luaeval('require(\"utils.codex_context\").active_file()')") ||
		!filepath.IsAbs(editor.Path) || editor.Pane == "" {
		return ""
	}
	var live struct {
		Result struct {
			Pane pane `json:"pane"`
		} `json:"result"`
	}
	if !readJSON(ctx, &live, "herdr", "pane", "get", editor.Pane) ||
		live.Result.Pane.ID != editor.Pane || live.Result.Pane.Workspace != workspace {
		return ""
	}
	return editor.Path
}

func readJSON(ctx context.Context, dst any, name string, args ...string) bool {
	data, err := exec.CommandContext(ctx, name, args...).Output()
	return err == nil && json.Unmarshal(data, dst) == nil
}
