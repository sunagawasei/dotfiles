// herdr-preview は HTML ファイルを Herdr の pane 内に画像として描画する。
package main

import (
	"fmt"
	"os"
	"strings"
)

func sanitize(s string) string {
	return strings.Map(func(c rune) rune {
		if c < 0x20 || (c >= 0x7f && c < 0xa0) {
			return ' '
		}
		return c
	}, s)
}

func main() {
	if len(os.Args) < 2 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: herdr-preview open [--workspace] [--keep] [--pane ID] <file.html> | view <file.html>")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "open":
		err = runOpen(os.Args[2:])
	case "view":
		err = runView(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command: %s", os.Args[1])
	}
	if err != nil {
		// エラーにはページ由来の文字列が混じるので、制御文字を端末へ流さない。
		_, _ = fmt.Fprintln(os.Stderr, "herdr-preview:", sanitize(err.Error()))
		os.Exit(1)
	}
}
