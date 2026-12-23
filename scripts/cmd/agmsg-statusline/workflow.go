package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type workflowStatus struct {
	State string `json:"state"`
	From  string `json:"from"`
	To    string `json:"to"`
	Phase string `json:"phase"`
}

func readWorkflow(client, id, codexHome string) workflowStatus {
	if !sessionID.MatchString(id) || (client == "codex" && codexHome == "") {
		return workflowStatus{}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return workflowStatus{}
	}
	agmsg := os.Getenv("AGMSG_STATUSLINE_AGMSG")
	if agmsg == "" {
		agmsg = filepath.Join(home, ".local", "bin", "agmsg")
	}
	var status workflowStatus
	data := cachedOutput(filepath.Join(home, ".cache", "agmsg-statusline", client+"-"+id), workflowTTL,
		func() []byte {
			return commandOutput(550*time.Millisecond, 2048, agmsg, "review-status", client, id, codexHome)
		})
	if json.Unmarshal(data, &status) != nil {
		return workflowStatus{}
	}
	return status
}

// statusline は毎秒起動されるため、review-status の起動は TTL に 1 回へ抑える。
const workflowTTL = 5 * time.Second

func cachedOutput(path string, ttl time.Duration, load func() []byte) []byte {
	if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) < ttl {
		if data, err := os.ReadFile(path); err == nil {
			return data
		}
	}
	data := load()
	// 失敗(空)はキャッシュせず、次回に取り直す。
	if !json.Valid(data) || os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return data
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "tmp-*")
	if err != nil {
		return data
	}
	_, werr := tmp.Write(data)
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), path) != nil {
		_ = os.Remove(tmp.Name())
	}
	return data
}

func (s workflowStatus) label(now time.Time) string {
	roles := map[string]string{"codex-review": "Review", "finding-triage": "Triage"}
	from, to := roles[s.From], roles[s.To]
	switch s.Phase {
	case "work-request":
		from, to = "", collaborationRole(s.To)
	case "work-result":
		from, to = collaborationRole(s.From), ""
	}
	frame := uint64(now.Unix())
	envelope := []string{from, [...]string{"󰇮·", "·󰇮"}[frame%2], to}
	var parts []string
	switch s.State {
	case "sending", "waiting":
		parts = envelope
	case "working":
		if usesEnvelope(s.To) {
			parts = envelope
			break
		}
		parts = []string{[...]string{"◰", "◳", "◲", "◱"}[frame%4], to}
	default:
		// 完了・中断・不明は、追跡を終えた後も1時間残って次の査読の追跡漏れを隠すため出さない
		return ""
	}
	return strings.Join(nonempty(parts), " ")
}

// Review・Triage・Research は処理中も送信中と同じ封筒で表示する。
func usesEnvelope(role string) bool {
	return role == "codex-review" || role == "finding-triage" || role == "codex-research"
}

func collaborationRole(name string) string {
	switch name {
	case "codex-research":
		return "Research"
	case "codex-review":
		return "Review"
	case "finding-triage":
		return "Triage"
	default:
		return safeText(strings.Join(strings.Fields(name), " "))
	}
}

func nonempty(parts []string) []string {
	used := parts[:0]
	for _, part := range parts {
		if part != "" {
			used = append(used, part)
		}
	}
	return used
}
