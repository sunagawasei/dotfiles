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
	data := commandOutput(550*time.Millisecond, 2048, agmsg, "review-status", client, id, codexHome)
	if json.Unmarshal(data, &status) != nil {
		return workflowStatus{}
	}
	return status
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
	case "result":
		parts = []string{"✔", from}
	case "interrupted":
		parts = []string{"⊘", to}
	case "unknown":
		if s.Phase == "work-result" {
			to = from
		}
		parts = []string{"?", to}
	default:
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
