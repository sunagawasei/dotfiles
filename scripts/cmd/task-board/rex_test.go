package main

import "testing"

func TestRexBoardLabels(t *testing.T) {
	for _, tc := range []struct{ status, mark, summary string }{
		{"queued", "[ ]", "[0/1] [ ] 検証"},
		{"waiting (確認中)", "[~]", "[0/1] [~] 検証"},
		{"running", "[>]", "[0/1] [>] 検証"},
		{"merged", "[x]", "[1/1] done"},
	} {
		v := boardView("test", board{Tasks: []task{{Title: "検証", Status: tc.status}}})
		if v.Summary != tc.summary || v.Tasks[0].Mark != tc.mark {
			t.Errorf("%s: got %q %q, want %q %q", tc.status, v.Summary, v.Tasks[0].Mark, tc.summary, tc.mark)
		}
	}
	if got := boardView("test", board{}).Summary; got != "[0/0] empty" {
		t.Errorf("empty board: %q", got)
	}
}
