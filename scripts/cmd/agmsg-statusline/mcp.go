package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

const footerURI = "ui://agmsg-statusline/footer"
const snapshotKey = "com.openai/codex-statusline-state"

type provider struct {
	home    string
	latest  footerDetails
	pending <-chan footerDetails
	monthly monthlyLimitCache
}

type footerDetailsKey struct {
	threadID string
	gitDir   string
}

type footerDetails struct {
	key      footerDetailsKey
	workflow workflowStatus
	branch   string
}

func (p *provider) details(snapshot codexSnapshot) footerDetails {
	key := footerDetailsKey{threadID: snapshot.Thread.ID}
	if cwd := snapshot.Thread.Workspace.CWD; filepath.IsAbs(cwd) && slices.Contains(snapshot.Config.Items, "git-branch") {
		key.gitDir = cwd
	}

	// Codex stops polling after a timeout. Use the last completed lookup and
	// keep at most one lookup in flight without delaying the MCP reply.
	select {
	case p.latest = <-p.pending:
		p.pending = nil
	default:
	}
	if p.pending == nil && key != (footerDetailsKey{}) {
		result := make(chan footerDetails, 1)
		p.pending = result
		go func() {
			details := footerDetails{
				key:      key,
				workflow: readWorkflow("codex", key.threadID, p.home),
			}
			if key.gitDir != "" {
				branch := commandOutput(100*time.Millisecond, 1024, "/usr/bin/git", "-C", key.gitDir, "symbolic-ref", "--quiet", "--short", "HEAD")
				details.branch = safeText(strings.TrimSpace(string(branch)))
			}
			result <- details
		}()
	}
	if p.latest.key == key {
		return p.latest
	}
	return footerDetails{}
}

type rpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params struct {
		URI  string                     `json:"uri"`
		Name string                     `json:"name"`
		Meta map[string]json.RawMessage `json:"_meta"`
	} `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type object = map[string]any

func serve(input io.Reader, output io.Writer, home string) error {
	p := provider{home: home}
	// Codex sends one JSON-RPC message per line over stdio.
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	encoder := json.NewEncoder(output)
	for scanner.Scan() {
		var req rpcRequest
		reply := object{"jsonrpc": "2.0", "id": nil}
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			reply["error"] = rpcError{-32700, "Invalid JSON-RPC request"}
		} else {
			if req.ID == nil {
				continue
			}
			reply["id"] = req.ID
			result, failure := p.respond(req)
			if failure != nil {
				reply["error"] = failure
			} else {
				reply["result"] = result
			}
		}
		if err := encoder.Encode(reply); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (p *provider) respond(req rpcRequest) (object, *rpcError) {
	switch req.Method {
	case "initialize":
		return object{
			"protocolVersion": "2025-06-18",
			"capabilities":    object{"tools": object{}, "resources": object{}},
			"serverInfo":      object{"name": "agmsg-statusline", "version": "1.0.0"},
		}, nil
	case "ping":
		return object{}, nil
	case "tools/list":
		return object{"tools": []object{{
			"name":        "statusline",
			"title":       "AGMSG statusline",
			"description": "Displays AGMSG collaboration activity in the local Codex footer.",
			"inputSchema": object{"type": "object", "properties": object{}},
			"_meta": object{"openai/ui": object{"entrypoints": []object{{
				"type": "statusline", "resourceUri": footerURI,
			}}}},
		}}}, nil
	case "tools/call":
		if req.Params.Name != "statusline" {
			return nil, &rpcError{-32602, "Unknown tool"}
		}
		return object{"content": []object{{"type": "text", "text": "Select AGMSG statusline in /statusline."}}}, nil
	case "resources/list":
		return object{"resources": []object{{"name": "footer", "uri": footerURI, "mimeType": "application/json"}}}, nil
	case "resources/templates/list":
		return object{"resourceTemplates": []object{}}, nil
	case "resources/read":
		if req.Params.URI != footerURI {
			return nil, &rpcError{-32602, "Unknown resource"}
		}
		var snapshot codexSnapshot
		if raw := req.Params.Meta[snapshotKey]; len(raw) > 0 {
			if json.Unmarshal(raw, &snapshot) != nil {
				snapshot = codexSnapshot{}
			}
		}
		now := time.Now()
		tree := render(snapshot, p.details(snapshot), p.monthly.label(p.home, now), now)
		body, err := json.Marshal(tree)
		if err != nil {
			return nil, &rpcError{-32603, "Could not encode statusline"}
		}
		return object{"contents": []object{{
			"uri": footerURI, "mimeType": "application/json", "text": string(body),
		}}}, nil
	default:
		return nil, &rpcError{-32601, "Method not found"}
	}
}

type codexSnapshot struct {
	Config struct {
		Items []string `json:"statusline_items"`
	} `json:"config"`
	Thread struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Model struct {
			Name                   string `json:"display_name"`
			Effort                 string `json:"reasoning_level"`
			ServiceTier            string `json:"service_tier"`
			ServiceTierDisplayName string `json:"service_tier_display_name"`
		} `json:"model"`
		Workspace struct {
			CWD string `json:"cwd"`
		} `json:"workspace"`
		Usage struct {
			Context struct {
				Used *float64 `json:"used_percentage"`
			} `json:"context"`
		} `json:"usage"`
	} `json:"thread"`
	Account struct {
		Limits []struct {
			ID        string       `json:"limit_id"`
			Primary   *limitWindow `json:"primary_limit"`
			Secondary *limitWindow `json:"secondary_limit"`
		} `json:"rate_limits"`
	} `json:"account"`
}

type limitWindow struct {
	Used    float64 `json:"used_percent"`
	Minutes int     `json:"window_minutes"`
}

func render(s codexSnapshot, details footerDetails, monthlyLabel string, now time.Time) object {
	parts := []object{}
	appendPart := func(color, value string) {
		if value == "" {
			return
		}
		if len(parts) > 0 {
			value = "│ " + value
		}
		parts = append(parts, coloredText(color, value))
	}
	appendPart("status-state", details.workflow.label(now))
	items := s.Config.Items
	if items == nil {
		items = []string{"model-with-reasoning", "current-dir", "thread-name"}
	}
	for _, item := range items {
		value, color := s.item(item, details.branch)
		appendPart(color, value)
	}
	appendPart("status-limit", monthlyLabel)
	return object{"type": "row", "props": object{"gap": 1, "wrap": "wrap"}, "children": parts}
}

func coloredText(color, value string) object {
	return object{"type": "text", "props": object{"color": color}, "children": []string{value}}
}

func (s codexSnapshot) item(item, branch string) (string, string) {
	thread := s.Thread
	switch item {
	case "model":
		return safeText(thread.Model.Name), "status-model"
	case "model-with-reasoning":
		return safeText(strings.TrimSpace(thread.Model.Name + " " + thread.Model.Effort)), "status-model"
	case "reasoning":
		return safeText(thread.Model.Effort), "status-model"
	case "fast-mode":
		if name := thread.Model.ServiceTierDisplayName; name != "" {
			return safeText(name), "status-model"
		}
		switch thread.Model.ServiceTier {
		case "fast":
			return "Fast", "status-model"
		case "normal":
			return "Standard", "status-model"
		}
	case "current-dir":
		home, _ := os.UserHomeDir()
		return safeText(displayDirectory(thread.Workspace.CWD, home)), "status-path"
	case "git-branch":
		return branch, "status-branch"
	case "thread-name", "thread-title":
		return safeText(thread.Name), "status-thread"
	case "context-used":
		if used := thread.Usage.Context.Used; used != nil {
			return fmt.Sprintf("Context %.0f%% used", *used), "status-usage"
		}
	case "five-hour-limit", "weekly-limit":
		name, minutes := "5h", 300
		if item == "weekly-limit" {
			name, minutes = "Week", 10080
		}
		for _, limit := range s.Account.Limits {
			if limit.ID == "codex" {
				for _, window := range []*limitWindow{limit.Primary, limit.Secondary} {
					if window != nil && window.Minutes == minutes {
						return fmt.Sprintf("%s %.0f%% left", name, max(0, 100-window.Used)), "status-limit"
					}
				}
			}
		}
	}
	return "", ""
}

func displayDirectory(path, home string) string {
	if !filepath.IsAbs(path) || !filepath.IsAbs(home) {
		return path
	}
	rel, err := filepath.Rel(home, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return path
	}
	if rel == "." {
		return "~"
	}
	return filepath.Join("~", rel)
}

func safeText(value string) string {
	runes := []rune(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value))
	if len(runes) > 160 {
		return string(runes[:159]) + "…"
	}
	return string(runes)
}
