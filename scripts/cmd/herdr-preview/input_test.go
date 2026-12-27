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

func TestViewNumber(t *testing.T) {
	t.Run("続けて打った数字は 2 桁の画面番号になる", func(t *testing.T) {
		if got := viewNumber(1, 2, 12); got != 12 {
			t.Fatalf("got %d", got)
		}
		if got := viewNumber(1, 0, 10); got != 10 {
			t.Fatalf("got %d", got)
		}
	})
	t.Run("2 桁の画面がなければ後の数字だけを使う", func(t *testing.T) {
		if got := viewNumber(1, 2, 5); got != 2 {
			t.Fatalf("got %d", got)
		}
	})
	t.Run("該当する画面がなければ 0", func(t *testing.T) {
		if got := viewNumber(0, 0, 12); got != 0 {
			t.Fatalf("got %d", got)
		}
		if got := viewNumber(0, 7, 5); got != 0 {
			t.Fatalf("got %d", got)
		}
	})
}
