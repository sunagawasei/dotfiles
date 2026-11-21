package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testThread = "12345678-abcd-4567-9876-123456789abc"

func TestDeliveryLabel(t *testing.T) {
	home := canonicalHome(t.TempDir())
	otherHome := t.TempDir()
	now := time.Now()
	registered := observation{Key: `["demo","reviewer"]`, Thread: testThread, CodexHome: home,
		State: "blocked", Reason: "thread_rollout_not_found:/hidden/thread/path", Checked: now}
	status := daemonStatus{
		Text: "agmsgd is running (fixture)",
		Codex: inventory{State: "ok", Seats: []observation{
			registered,
			{Key: `["demo","sibling"]`, Thread: testThread, CodexHome: otherHome, State: "addressable", Checked: now},
			{Key: `["demo","unrelated"]`, Thread: "00000000-abcd-4567-9876-123456789abc", CodexHome: home, State: "addressable", Checked: now},
		}},
		Claude: inventory{State: "ok", Seats: []observation{
			{Key: `["s-` + testThread + `","worker"]`, State: "addressable", Checked: now},
			{Key: `["s-` + testThread + `","claude"]`, State: "unaddressable", Reason: "delivery_chosen_monitor", Checked: now},
		}},
	}
	t.Run("Codex matches thread and home", func(t *testing.T) {
		if got := status.label("codex", testThread, home, now); got != "AGMSG daemon:up last:blocked (thread rollout not found)" {
			t.Fatal(got)
		}
	})
	t.Run("unidentified Codex home", func(t *testing.T) {
		if got := status.label("codex", testThread, "", now); got != "AGMSG daemon:up route:?" {
			t.Fatal(got)
		}
	})
	t.Run("unobserved Codex seat", func(t *testing.T) {
		if got := status.label("codex", testThread, filepath.Join(home, "other"), now); got != "AGMSG daemon:up route:unobserved" {
			t.Fatal(got)
		}
	})
	t.Run("Claude ignores worker seats", func(t *testing.T) {
		if got := status.label("claude", testThread, "", now); got != "AGMSG daemon:up last:monitor" {
			t.Fatal(got)
		}
	})
	t.Run("stopped daemon hides old observations", func(t *testing.T) {
		stopped := status
		stopped.Text = "agmsgd is stopped (intent is on)"
		if got := stopped.label("codex", testThread, home, now); got != "AGMSG daemon:down" {
			t.Fatal(got)
		}
	})
	t.Run("expired observation hides reason", func(t *testing.T) {
		if got := status.label("codex", testThread, home, now.Add(2*time.Minute)); got != "AGMSG daemon:up last:stale" {
			t.Fatal(got)
		}
	})
	t.Run("multiple seats keep separate counts", func(t *testing.T) {
		status.Codex.Seats = append(status.Codex.Seats,
			observation{Key: `["demo","helper"]`, Thread: testThread, CodexHome: home, State: "bridged", Checked: now})
		if got := status.label("codex", testThread, home, now); got != "AGMSG daemon:up last:bridge=1/blocked=1" {
			t.Fatal(got)
		}
	})
}

func TestCommandOutput(t *testing.T) {
	t.Run("nonzero exit retains health JSON", func(t *testing.T) {
		out := commandOutput(time.Second, 1024, "/bin/sh", "-c", `printf '{"text":"agmsgd is stopped"}'; exit 1`)
		if !strings.Contains(string(out), "agmsgd is stopped") {
			t.Fatalf("output = %q", out)
		}
	})
	t.Run("oversized output is discarded", func(t *testing.T) {
		if out := commandOutput(time.Second, 4, "/bin/sh", "-c", "printf 12345"); out != nil {
			t.Fatalf("output = %q", out)
		}
	})
	t.Run("hung descendants are interrupted", func(t *testing.T) {
		start := time.Now()
		out := commandOutput(100*time.Millisecond, 1024, "/bin/sh", "-c", "sleep 10 & wait")
		if out != nil || time.Since(start) > time.Second {
			t.Fatalf("output = %q after %s", out, time.Since(start))
		}
	})
}
