package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const maxStatusBytes = 1 << 20

var sessionID = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

type observation struct {
	Key       string    `json:"seat"`
	Thread    string    `json:"thread"`
	CodexHome string    `json:"codex_home"`
	State     string    `json:"state"`
	Reason    string    `json:"reason"`
	Checked   time.Time `json:"checked_at"`
}

type inventory struct {
	State string        `json:"state"`
	Seats []observation `json:"seats"`
}

type daemonStatus struct {
	Text   string    `json:"text"`
	Codex  inventory `json:"codex_seats"`
	Claude inventory `json:"claude_code_seats"`
}

func readStatus() daemonStatus {
	var status daemonStatus
	home, err := os.UserHomeDir()
	if err != nil {
		return status
	}
	agmsg := filepath.Join(home, ".local", "bin", "agmsg")
	output := commandOutput(550*time.Millisecond, maxStatusBytes, agmsg, "daemon", "status", "--json")
	if json.Unmarshal(output, &status) != nil {
		return daemonStatus{}
	}
	return status
}

func commandOutput(timeout time.Duration, limit int, name string, args ...string) []byte {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 50 * time.Millisecond
	out := cappedOutput{remaining: limit, cancel: cancel}
	cmd.Stdout = &out
	err := cmd.Run()
	var exited *exec.ExitError
	// AGMSG reports a known unhealthy daemon through JSON and a nonzero exit.
	if ctx.Err() != nil || (err != nil && !errors.As(err, &exited)) {
		return nil
	}
	return out.buffer.Bytes()
}

type cappedOutput struct {
	buffer    bytes.Buffer
	remaining int
	cancel    context.CancelFunc
}

func (o *cappedOutput) Write(p []byte) (int, error) {
	if len(p) > o.remaining {
		o.cancel()
		return 0, errors.New("status output exceeds limit")
	}
	o.remaining -= len(p)
	return o.buffer.Write(p)
}

func canonicalHome(home string) string {
	if !filepath.IsAbs(home) {
		return ""
	}
	real, err := filepath.EvalSymlinks(home)
	if err != nil {
		return ""
	}
	return real
}

func (s daemonStatus) daemonLabel() string {
	switch {
	case strings.HasPrefix(s.Text, "agmsgd is running ("):
		return "up"
	case strings.HasPrefix(s.Text, "agmsgd is not in use"), s.Text == "agmsgd has never been started":
		return "off"
	case strings.HasPrefix(s.Text, "agmsgd is starting"):
		return "starting"
	case strings.HasPrefix(s.Text, "agmsgd is stopping"):
		return "stopping"
	case strings.HasPrefix(s.Text, "agmsgd is stopped"),
		strings.HasPrefix(s.Text, "agmsgd stopped"),
		strings.HasPrefix(s.Text, "agmsgd failed to start"),
		strings.HasPrefix(s.Text, "agmsgd's record says ready"):
		return "down"
	default:
		return "?"
	}
}

func (s daemonStatus) label(client, id, home string, now time.Time) string {
	daemon := s.daemonLabel()
	label := "AGMSG daemon:" + daemon
	if daemon != "up" {
		return label
	}

	seats := s.Codex
	if client == "claude" {
		seats = s.Claude
	}
	if seats.State != "ok" || !sessionID.MatchString(id) || (client == "codex" && home == "") {
		return label + " route:?"
	}

	var matches []observation
	homes := make(map[string]string)
	for _, seat := range seats.Seats {
		var identity []string
		if json.Unmarshal([]byte(seat.Key), &identity) != nil || len(identity) != 2 || identity[1] == "" {
			continue
		}
		if client == "claude" {
			if identity[0] != "s-"+id || identity[1] != "claude" {
				continue
			}
		} else {
			if seat.Thread != id {
				continue
			}
			resolved, known := homes[seat.CodexHome]
			if !known {
				resolved = canonicalHome(seat.CodexHome)
				homes[seat.CodexHome] = resolved
			}
			if resolved != home {
				continue
			}
		}
		matches = append(matches, seat)
	}
	if len(matches) == 0 {
		return label + " route:unobserved"
	}

	if len(matches) == 1 {
		seat := matches[0]
		state := seatLabel(seat, now)
		return label + " last:" + state + routeDetail(state, seat.Reason)
	}
	counts := make(map[string]int)
	for _, seat := range matches {
		counts[seatLabel(seat, now)]++
	}
	var states []string
	for _, state := range []string{"direct", "bridge", "blocked", "missing", "monitor", "turn", "off", "stale", "?"} {
		if count := counts[state]; count > 0 {
			states = append(states, fmt.Sprintf("%s=%d", state, count))
		}
	}
	return label + " last:" + strings.Join(states, "/")
}

func routeDetail(state, reason string) string {
	if state == "stale" {
		return ""
	}
	code, _, _ := strings.Cut(reason, ":")
	switch code {
	case "bridge_stopped", "thread_rollout_not_found", "codex_home_mismatch",
		"seat_registration_missing", "role_session_missing", "messaging_destination_missing",
		"messaging_socket_missing", "shared_codex_home_queue_pending":
		return " (" + strings.ReplaceAll(code, "_", " ") + ")"
	default:
		return ""
	}
}

func seatLabel(seat observation, now time.Time) string {
	if seat.Checked.IsZero() || now.Sub(seat.Checked) > time.Minute || seat.Checked.After(now) {
		return "stale"
	}
	switch seat.Reason {
	case "delivery_chosen_monitor":
		return "monitor"
	case "delivery_chosen_turn":
		return "turn"
	case "delivery_chosen_off":
		return "off"
	}
	switch seat.State {
	case "addressable":
		return "direct"
	case "bridged":
		return "bridge"
	case "blocked":
		return "blocked"
	case "unaddressable":
		return "missing"
	default:
		return "?"
	}
}
