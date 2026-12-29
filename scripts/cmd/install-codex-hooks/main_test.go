package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergePreservesAgmsgAndAddsHerdr(t *testing.T) {
	dir := t.TempDir()
	public := filepath.Join(dir, "codex", "hooks.public.json")
	codexHome := filepath.Join(dir, "codex-home")
	if err := os.MkdirAll(filepath.Dir(public), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(public, []byte(publicHooksJSON()), 0o644); err != nil {
		t.Fatal(err)
	}
	existing := `{
  "hooks": {
    "SessionEnd": [{
      "matcher": "x",
      "hooks": [{ "type": "command", "command": "/tmp/agmsg-stub", "async": true }]
    }]
  },
  "statusMessage": "keep"
}
`
	if err := os.MkdirAll(codexHome, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(codexHome, "hooks.json"), []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	prevHome := os.Getenv("CODEX_HOME")
	if err := os.Setenv("CODEX_HOME", codexHome); err != nil {
		t.Fatal(err)
	}
	oldWd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
		if prevHome == "" {
			_ = os.Unsetenv("CODEX_HOME")
		} else {
			_ = os.Setenv("CODEX_HOME", prevHome)
		}
	})

	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(codexHome, "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "statusMessage") {
		t.Fatal("top-level field statusMessage was dropped")
	}
	if !strings.Contains(string(raw), `"async": true`) {
		t.Fatal("SessionEnd async field was dropped")
	}
	if !eventHasHerdrTaskLabelFromFile(raw, "SessionStart") || !eventHasHerdrTaskLabelFromFile(raw, "Stop") {
		t.Fatalf("herdr-task-label missing in output:\n%s", raw)
	}
	if !strings.Contains(string(raw), herdrTitleCmd) {
		t.Fatal("workspace title hook is missing")
	}
	if !strings.Contains(string(raw), taskBoardStartCmd) {
		t.Fatal("task-board-start hook is missing")
	}
}

func TestMergeIdempotent(t *testing.T) {
	dir := t.TempDir()
	public := filepath.Join(dir, "codex", "hooks.public.json")
	codexHome := filepath.Join(dir, "codex-home")
	if err := os.MkdirAll(filepath.Dir(public), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(public, []byte(publicHooksJSON()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(codexHome, 0o755); err != nil {
		t.Fatal(err)
	}

	prevHome := os.Getenv("CODEX_HOME")
	if err := os.Setenv("CODEX_HOME", codexHome); err != nil {
		t.Fatal(err)
	}
	oldWd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
		if prevHome == "" {
			_ = os.Unsetenv("CODEX_HOME")
		} else {
			_ = os.Setenv("CODEX_HOME", prevHome)
		}
	})

	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(filepath.Join(codexHome, "hooks.json"))
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(filepath.Join(codexHome, "hooks.json"))
	var a, b map[string]any
	_ = json.Unmarshal(first, &a)
	_ = json.Unmarshal(second, &b)
	stopA, _ := json.Marshal(a["hooks"].(map[string]any)["Stop"])
	stopB, _ := json.Marshal(b["hooks"].(map[string]any)["Stop"])
	if string(stopA) != string(stopB) {
		t.Fatalf("duplicate Stop groups:\n%s\n---\n%s", stopA, stopB)
	}
}

func eventHasHerdrTaskLabelFromFile(raw []byte, event string) bool {
	var doc struct {
		Hooks map[string]json.RawMessage `json:"hooks"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return false
	}
	var groups []matcherGroup
	if json.Unmarshal(doc.Hooks[event], &groups) != nil {
		return false
	}
	for _, group := range groups {
		for _, hook := range group.Hooks {
			if hookCommand(hook) == herdrTaskLabelCmd {
				return true
			}
		}
	}
	return false
}

func TestResolveCodexHomeDefault(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	prev := os.Getenv("CODEX_HOME")
	_ = os.Unsetenv("CODEX_HOME")
	t.Cleanup(func() {
		if prev == "" {
			_ = os.Unsetenv("CODEX_HOME")
		} else {
			_ = os.Setenv("CODEX_HOME", prev)
		}
	})
	got, fromEnv := resolveCodexHome(home)
	want := filepath.Join(home, ".codex")
	if got != want || fromEnv {
		t.Fatalf("got %q fromEnv=%v want %q false", got, fromEnv, want)
	}
}

func TestMergeNotSkippedBySubstringInOtherCommand(t *testing.T) {
	dir := t.TempDir()
	public := filepath.Join(dir, "codex", "hooks.public.json")
	codexHome := filepath.Join(dir, "codex-home")
	if err := os.MkdirAll(filepath.Dir(public), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(public, []byte(publicHooksJSON()), 0o644); err != nil {
		t.Fatal(err)
	}
	existing := `{
  "hooks": {
    "SessionStart": [{
      "matcher": "",
      "hooks": [{ "type": "command", "command": "echo ~/.config/claude/hooks/herdr-task-label" }]
    }]
  }
}
`
	if err := os.MkdirAll(codexHome, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(codexHome, "hooks.json"), []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	setCodexHomeTestEnv(t, dir, codexHome)
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(codexHome, "hooks.json"))
	if !eventHasHerdrTaskLabelFromFile(raw, "SessionStart") {
		t.Fatalf("herdr hook not added:\n%s", raw)
	}
}

func TestMergePreservesFileMode(t *testing.T) {
	dir := t.TempDir()
	public := filepath.Join(dir, "codex", "hooks.public.json")
	codexHome := filepath.Join(dir, "codex-home")
	hooksPath := filepath.Join(codexHome, "hooks.json")
	if err := os.MkdirAll(filepath.Dir(public), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(public, []byte(publicHooksJSON()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(codexHome, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hooksPath, []byte(`{"hooks":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	setCodexHomeTestEnv(t, dir, codexHome)
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(hooksPath)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("mode=%o want 0600", st.Mode().Perm())
	}
}

func TestMergeUpdatesManagedTimeout(t *testing.T) {
	dir := t.TempDir()
	public := filepath.Join(dir, "codex", "hooks.public.json")
	codexHome := filepath.Join(dir, "codex-home")
	if err := os.MkdirAll(filepath.Dir(public), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(public, []byte(publicHooksJSONWithTimeout(10)), 0o644); err != nil {
		t.Fatal(err)
	}
	existing := `{
  "hooks": {
    "Stop": [{
      "matcher": "",
      "hooks": [{ "type": "command", "command": "` + herdrTaskLabelCmd + `", "timeout": 5 }]
    }]
  }
}
`
	if err := os.MkdirAll(codexHome, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(codexHome, "hooks.json"), []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	setCodexHomeTestEnv(t, dir, codexHome)
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(codexHome, "hooks.json"))
	if !strings.Contains(string(raw), `"timeout": 10`) {
		t.Fatalf("timeout not updated:\n%s", raw)
	}
}

func setCodexHomeTestEnv(t *testing.T, repoDir, codexHome string) {
	t.Helper()
	prevHome := os.Getenv("CODEX_HOME")
	if err := os.Setenv("CODEX_HOME", codexHome); err != nil {
		t.Fatal(err)
	}
	oldWd, _ := os.Getwd()
	if err := os.Chdir(repoDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
		if prevHome == "" {
			_ = os.Unsetenv("CODEX_HOME")
		} else {
			_ = os.Setenv("CODEX_HOME", prevHome)
		}
	})
}

func publicHooksJSON() string {
	return publicHooksJSONWithTimeout(5)
}

func TestMergeHooksNullDoesNotPanic(t *testing.T) {
	dir := t.TempDir()
	public := filepath.Join(dir, "codex", "hooks.public.json")
	codexHome := filepath.Join(dir, "codex-home")
	if err := os.MkdirAll(filepath.Dir(public), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(public, []byte(publicHooksJSON()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(codexHome, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(codexHome, "hooks.json"), []byte(`{"hooks":null}`), 0o644); err != nil {
		t.Fatal(err)
	}
	setCodexHomeTestEnv(t, dir, codexHome)
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
}

func TestInstallWritesThroughSymlink(t *testing.T) {
	dir := t.TempDir()
	public := filepath.Join(dir, "codex", "hooks.public.json")
	codexHome := filepath.Join(dir, "codex-home")
	target := filepath.Join(codexHome, "hooks-target.json")
	link := filepath.Join(codexHome, "hooks.json")
	if err := os.MkdirAll(filepath.Dir(public), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(public, []byte(publicHooksJSON()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(codexHome, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(`{"hooks":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	intermediate := filepath.Join(codexHome, "hooks-intermediate.json")
	if err := os.Symlink("hooks-target.json", intermediate); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("hooks-intermediate.json", link); err != nil {
		t.Fatal(err)
	}
	setCodexHomeTestEnv(t, dir, codexHome)
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	st, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode()&os.ModeSymlink == 0 {
		t.Fatal("hooks.json symlink was replaced by a regular file")
	}
	if _, err := os.Readlink(intermediate); err != nil {
		t.Fatalf("intermediate symlink was replaced: %v", err)
	}
	raw, err := os.ReadFile(target)
	if err != nil || !strings.Contains(string(raw), herdrTaskLabelCmd) {
		t.Fatalf("symlink target not updated: %v %s", err, raw)
	}
}

func TestSyncReplacesResumeMatcherGroup(t *testing.T) {
	dir := t.TempDir()
	public := filepath.Join(dir, "codex", "hooks.public.json")
	codexHome := filepath.Join(dir, "codex-home")
	if err := os.MkdirAll(filepath.Dir(public), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(public, []byte(publicHooksJSON()), 0o644); err != nil {
		t.Fatal(err)
	}
	existing := `{
  "hooks": {
    "SessionStart": [{
      "matcher": "^resume$",
      "group_extension": "keep",
      "hooks": [{ "type": "command", "command": "` + herdrTaskLabelCmd + `", "timeout": 5 }]
    }]
  }
}
`
	if err := os.MkdirAll(codexHome, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(codexHome, "hooks.json"), []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	setCodexHomeTestEnv(t, dir, codexHome)
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(codexHome, "hooks.json"))
	if strings.Contains(string(raw), "^resume$") {
		t.Fatalf("resume matcher not replaced:\n%s", raw)
	}
	if !strings.Contains(string(raw), `"group_extension": "keep"`) {
		t.Fatalf("group extension was dropped:\n%s", raw)
	}
}

func TestSyncPreservesMixedResumeGroup(t *testing.T) {
	template, err := hooksSection([]byte(publicHooksJSONWithTimeout(10)))
	if err != nil {
		t.Fatal(err)
	}
	existing := json.RawMessage(`[{
	  "matcher":"^resume$",
	  "group_extension":"keep",
	  "hooks":[
	    {"type":"command","command":"` + herdrTaskLabelCmd + `","timeout":5},
	    {"type":"command","command":"/tmp/other-hook","hook_extension":true}
	  ]
	}]`)
	got, err := syncHerdrFromTemplate(existing, template["SessionStart"], herdrTaskLabelCmd)
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"group_extension":"keep","hooks":[{"type":"command","command":"/tmp/other-hook","hook_extension":true}],"matcher":"^resume$"},{"hooks":[{"type":"command","command":"` + herdrTaskLabelCmd + `","timeout":10}],"matcher":""}]`
	if string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	again, err := syncHerdrFromTemplate(got, template["SessionStart"], herdrTaskLabelCmd)
	if err != nil || string(again) != string(got) {
		t.Fatalf("second merge: %s, %v", again, err)
	}
}

func publicHooksJSONWithTimeout(sec int) string {
	return `{
  "hooks": {
    "SessionStart": [{
      "matcher": "",
      "hooks": [{ "type": "command", "command": "` + herdrTaskLabelCmd + `", "timeout": ` + fmt.Sprintf("%d", sec) + ` }]
    }],
    "UserPromptSubmit": [{
      "hooks": [{ "type": "command", "command": "~/.config/claude/hooks/herdr-title --workspace-only", "timeout": 5 }]
    }, {
      "hooks": [{ "type": "command", "command": "~/.config/codex/bin/nvim-context", "timeout": 2 }]
    }, {
      "matcher": "",
      "hooks": [{ "type": "command", "command": "~/.config/claude/hooks/task-board-start", "timeout": 5 }]
    }],
    "Stop": [{
      "matcher": "",
      "hooks": [{ "type": "command", "command": "` + herdrTaskLabelCmd + `", "timeout": ` + fmt.Sprintf("%d", sec) + ` }]
    }]
  }
}
`
}
