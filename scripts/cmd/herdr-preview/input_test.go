package main

import (
	"slices"
	"testing"
)

func TestParseInputViewKeys(t *testing.T) {
	t.Run("1〜9 が画面番号になる", func(t *testing.T) {
		events, _ := parseInput("123456789")
		var got []int
		for _, e := range events {
			if e.act == actView {
				got = append(got, e.n)
			}
		}
		if want := []int{0, 1, 2, 3, 4, 5, 6, 7, 8}; !slices.Equal(got, want) {
			t.Fatalf("views = %v, want %v", got, want)
		}
	})
}
