package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var home, _ = os.UserHomeDir()

type target struct{ pane, agent, session string }

func herdr(args ...string) ([]byte, error) {
	bin := os.Getenv("HERDR_BIN_PATH")
	if bin == "" {
		bin = "herdr"
	}
	return exec.Command(bin, args...).CombinedOutput()
}

func findTarget(pane string) (target, error) {
	out, err := herdr("pane", "get", pane)
	if err != nil {
		return target{}, fmt.Errorf("pane get: %w", err)
	}
	var r struct {
		Result struct {
			Pane struct {
				Agent   string `json:"agent"`
				Session struct {
					Value string `json:"value"`
				} `json:"agent_session"`
			} `json:"pane"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		return target{}, err
	}
	t := target{pane, r.Result.Pane.Agent, r.Result.Pane.Session.Value}
	if t.agent == "cursor" && t.session == "" {
		t.session = cursorSession(pane)
	}
	return t, nil
}

// cursor-agent resume は sessionStart hook を呼ばないので、開いているチャット DB から ID を得る。
func cursorSession(pane string) string {
	out, err := herdr("pane", "process-info", "--pane", pane)
	if err != nil {
		return ""
	}
	var r struct {
		Result struct {
			Info struct {
				Processes []struct {
					PID int `json:"pid"`
				} `json:"foreground_processes"`
			} `json:"process_info"`
		} `json:"result"`
	}
	if json.Unmarshal(out, &r) != nil || len(r.Result.Info.Processes) == 0 {
		return ""
	}
	pids := make([]string, len(r.Result.Info.Processes))
	for i, p := range r.Result.Info.Processes {
		pids[i] = strconv.Itoa(p.PID)
	}
	// 一部の pid が終了していると非 0 で返るため、終了コードは見ない。
	files, _ := exec.Command("/usr/sbin/lsof", "-p", strings.Join(pids, ","), "-Fn").Output()
	return chatSession(string(files))
}

// chatSession は lsof -Fn の出力から、最後に更新されたチャットの ID を返す。
func chatSession(lsof string) string {
	id, newest := "", time.Time{}
	for line := range strings.Lines(lsof) {
		m := chatDB.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		var mod time.Time
		for _, f := range []string{m[1], m[1] + "-wal"} {
			if fi, err := os.Stat(f); err == nil && fi.ModTime().After(mod) {
				mod = fi.ModTime()
			}
		}
		if id == "" || mod.After(newest) {
			id, newest = m[2], mod
		}
	}
	return id
}

var chatDB = regexp.MustCompile(`^n(.*/chats/[^/]+/([^/]+)/store\.db)$`)

func transcript(t target) string {
	var root, suffix string
	switch t.agent {
	case "claude":
		root, suffix = filepath.Join(configDir("CLAUDE_CONFIG_DIR", "claude"), "projects"), t.session+".jsonl"
	case "codex":
		root, suffix = filepath.Join(configDir("CODEX_HOME", "codex"), "sessions"), "-"+t.session+".jsonl"
	case "cursor":
		root, suffix = filepath.Join(home, ".cursor/projects"), t.session+".jsonl"
	}
	if root == "" || t.session == "" {
		return ""
	}
	found := ""
	// 読めないディレクトリは飛ばし、見つからなければ文脈なしで動く。
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, suffix) && !strings.Contains(p, "/subagents/") {
			found = p
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

type block struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// 本人とエージェントの発言だけを拾い、ツールの入出力は読まない。
func messages(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	var out []string
	rd := bufio.NewReader(f)
	for {
		line, err := rd.ReadBytes('\n')
		var e struct {
			Type, Role string
			IsMeta     bool `json:"isMeta"`
			Message    struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
			Payload struct {
				Type, Role string
				Content    json.RawMessage `json:"content"`
			} `json:"payload"`
		}
		if json.Unmarshal(line, &e) == nil && !e.IsMeta {
			role, raw := "", e.Message.Content
			switch {
			case e.Type == "user" || e.Type == "assistant":
				role = e.Type
			case e.Type == "response_item" && e.Payload.Type == "message":
				role, raw = e.Payload.Role, e.Payload.Content
			case e.Role != "":
				role = e.Role
			}
			if role == "user" || role == "assistant" {
				var text string
				if json.Unmarshal(raw, &text) != nil {
					var bs []block
					_ = json.Unmarshal(raw, &bs)
					for _, b := range bs {
						if strings.HasSuffix(b.Type, "text") {
							text += b.Text
						}
					}
				}
				text = strings.TrimSpace(text)
				if text != "" && !strings.HasPrefix(text, "<") {
					if r := []rune(text); len(r) > 1500 {
						text = string(r[:1500])
					}
					out = append(out, role+": "+text)
				}
			}
		}
		if err != nil {
			break
		}
	}
	return out
}

func last[T any](s []T, n int) []T {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

func configDir(env, name string) string {
	if d := os.Getenv(env); d != "" {
		return d
	}
	return filepath.Join(home, ".config", name)
}
