package main

import (
	"strings"
	"testing"
)

func TestClippedTableRow(t *testing.T) {
	for name, tc := range map[string]struct {
		screen string
		row    int
		ok     bool
	}{
		"right clipped": {"text\n  ┌───┬──…\n  │ a │ b…\n\n❯", 3, true},
		"left clipped":  {"⏺ …──┬───┐\nprose", 1, true},
		"lowest table":  {"│ a…\n\n│ b…\n", 3, true},
		"fits":          {"│ a │ b │\n", 0, false},
		"clipped prose": {"長い文…\n", 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			row, ok := clippedTableRow(tc.screen)
			if row != tc.row || ok != tc.ok {
				t.Errorf("got (%d, %v), want (%d, %v)", row, ok, tc.row, tc.ok)
			}
		})
	}
}

func TestRunSideways(t *testing.T) {
	for name, tc := range map[string]struct {
		agent, screen, want string
	}{
		"claude with table":    {"claude", "│ a…", "send-text w1:p1 " + strings.Repeat("\x1b[<67;10;1M", tableSteps)},
		"claude without table": {"claude", "plain", "send-keys w1:p1 alt+l"},
		"other pane":           {"", "│ a…", "send-keys w1:p1 alt+l"},
	} {
		t.Run(name, func(t *testing.T) {
			var last string
			exe := func(_ string, args ...string) ([]byte, error) {
				switch args[1] {
				case "get":
					return []byte(`{"result":{"pane":{"pane_id":"w1:p1","agent":"` + tc.agent + `"}}}`), nil
				case "read":
					return []byte(tc.screen), nil
				}
				last = strings.Join(args[1:], " ")
				return nil, nil
			}
			env := map[string]string{"HERDR_ACTIVE_PANE_ID": "w1:p1"}
			if err := run([]string{"alt+l"}, func(k string) string { return env[k] }, exe); err != nil {
				t.Fatal(err)
			}
			if last != tc.want {
				t.Errorf("got %q, want %q", last, tc.want)
			}
		})
	}
}
