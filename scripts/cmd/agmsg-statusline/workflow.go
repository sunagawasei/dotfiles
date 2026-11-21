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
	frame := uint64(now.Unix())
	var parts []string
	switch s.State {
	case "sending":
		parts = []string{from, [...]string{"󰇮·", "·󰇮"}[frame%2], to}
	case "working":
		parts = []string{[...]string{"◰", "◳", "◲", "◱"}[frame%4], to}
	case "waiting":
		parts = []string{"󰇰", to}
	case "result":
		parts = []string{"✔", from}
	case "interrupted":
		parts = []string{"⊘", to}
	case "unknown":
		parts = []string{"?", to}
	default:
		return ""
	}
	return strings.Join(nonempty(parts), " ")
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
