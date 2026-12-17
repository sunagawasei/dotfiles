package herdrstack

import (
	"slices"
	"strings"
	"testing"
)

const sampleNix = `{ herdr }:
let
  # コメント内の ./patches/herdr-ignored.patch は無視される
  patches = [
    ./patches/herdr-a.patch
    ./patches/herdr-b.patch
    ./patches/herdr-combined-frame-digest.patch
  ];
in
{ }
`

func TestParsePatchList(t *testing.T) {
	t.Run("順序どおりに返しコメント行は無視する", func(t *testing.T) {
		got, err := ParsePatchList([]byte(sampleNix))
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"herdr-a.patch", "herdr-b.patch", "herdr-combined-frame-digest.patch"}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})
	t.Run("patches ブロックが無ければエラー", func(t *testing.T) {
		if _, err := ParsePatchList([]byte("{ }")); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("重複はエラー", func(t *testing.T) {
		nix := "patches = [\n ./patches/x.patch\n ./patches/x.patch\n];"
		if _, err := ParsePatchList([]byte(nix)); err == nil || !strings.Contains(err.Error(), "more than once") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("エントリが空ならエラー", func(t *testing.T) {
		if _, err := ParsePatchList([]byte("patches = [ ];")); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestCheckStack(t *testing.T) {
	listed := []string{"a.patch", "b.patch", "c.patch"}
	t.Run("一致", func(t *testing.T) {
		if err := CheckStack(listed, listed); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("未登録の commit", func(t *testing.T) {
		err := CheckStack([]string{"a.patch", "b.patch", "c.patch", "d.patch"}, listed)
		if err == nil || !strings.Contains(err.Error(), "d.patch") || !strings.Contains(err.Error(), "not registered") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("commit の欠落", func(t *testing.T) {
		err := CheckStack([]string{"a.patch", "b.patch"}, listed)
		if err == nil || !strings.Contains(err.Error(), "c.patch") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("順序違い", func(t *testing.T) {
		err := CheckStack([]string{"a.patch", "c.patch", "b.patch"}, listed)
		if err == nil || !strings.Contains(err.Error(), "position 2") {
			t.Fatalf("got %v", err)
		}
	})
}

func TestValidateSubject(t *testing.T) {
	for _, ok := range []string{"herdr-a.patch", "x.patch"} {
		if err := ValidateSubject(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"fix: something", "../x.patch", "a b.patch", ".hidden.patch", "x.diff", ""} {
		if err := ValidateSubject(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
