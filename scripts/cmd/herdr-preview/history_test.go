package main

import (
	"bufio"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fakeHerdr は pane の集合を $FAKE_DIR のファイルとして持つ herdr CLI の代役。
const fakeHerdr = `#!/bin/sh
cd "$FAKE_DIR" || exit 1
case "$1 $2" in
"pane get")
  printf '{"result":{"pane":{"pane_id":"%s","workspace_id":"w1","terminal_id":"term_%s"}}}' "$3" "$3" ;;
"tab create"|"workspace create")
  n=$(($(cat counter 2>/dev/null || echo 0) + 1)); echo "$n" >counter; : >"pane_p$n"
  printf '{"result":{"root_pane":{"pane_id":"p%s","tab_id":"t%s","workspace_id":"w1","terminal_id":"term_p%s"}}}' "$n" "$n" "$n" ;;
"pane run")
  ready=${4#*--ready \'}; ready=${ready%%\'*}
  echo "${FAKE_STATUS:-ok}" >"$ready" ;;
"pane list")
  sep=; printf '{"result":{"panes":['
  for f in pane_*; do p=${f#pane_}; printf '%s{"pane_id":"%s","terminal_id":"term_%s"}' "$sep" "$p" "$p"; sep=,; done
  printf ']}}' ;;
"pane close") rm "pane_$3" ;;
"tab close") rm "pane_p${3#t}" ;;
esac
`

func setup(t *testing.T) (dir, file string) {
	t.Helper()
	// unix socket のパス長制限があるので t.TempDir は使わない。
	dir, err := os.MkdirTemp("/tmp", "hp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "s")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_, _ = bufio.NewReader(c).ReadBytes('\n')
			_, _ = c.Write([]byte(`{"result":{"cell_width_px":8,"cell_height_px":16,"file_frame_transport":"direct-kitty"}}` + "\n"))
			_ = c.Close()
		}
	}()
	bin := filepath.Join(dir, "herdr")
	file = filepath.Join(dir, "mock.html")
	for path, body := range map[string]string{bin: fakeHerdr, file: "<p>mock</p>", filepath.Join(dir, "pane_user"): ""} {
		if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HERDR_SOCKET_PATH", sock)
	t.Setenv("HERDR_BIN_PATH", bin)
	t.Setenv("FAKE_DIR", dir)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	return dir, file
}

func assertPanes(t *testing.T, dir string, want ...string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "pane_*"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		got = append(got, strings.TrimPrefix(filepath.Base(f), "pane_"))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("panes = %v, want %v", got, want)
	}
}

func open(t *testing.T, args ...string) {
	t.Helper()
	if err := runOpen(args); err != nil {
		t.Fatal(err)
	}
}

func TestOpenClosesPrevious(t *testing.T) {
	t.Run("開き直すと前回分を閉じる", func(t *testing.T) {
		dir, file := setup(t)
		open(t, "--pane", "a", file)
		open(t, "--pane", "a", "--workspace", file)
		open(t, "--pane", "a", file)
		assertPanes(t, dir, "user", "p3")
	})
	t.Run("別の呼び出し元の分は閉じない", func(t *testing.T) {
		dir, file := setup(t)
		open(t, "--pane", "a", file)
		open(t, "--pane", "b", file)
		assertPanes(t, dir, "user", "p1", "p2")
	})
	t.Run("描画に失敗したら前回分を残す", func(t *testing.T) {
		dir, file := setup(t)
		open(t, "--pane", "a", file)
		t.Setenv("FAKE_STATUS", "render failed")
		if err := runOpen([]string{"--pane", "a", file}); err == nil {
			t.Fatal("want error")
		}
		assertPanes(t, dir, "user", "p1")
	})
	t.Run("keep で残した分は次の通常の open で閉じる", func(t *testing.T) {
		dir, file := setup(t)
		open(t, "--pane", "a", file)
		open(t, "--pane", "a", "--keep", file)
		assertPanes(t, dir, "user", "p1", "p2")
		open(t, "--pane", "a", file)
		assertPanes(t, dir, "user", "p3")
	})
}
