package main

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	blankRun = regexp.MustCompile(`\n\s*\n`)
	boldMark = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	codeMark = regexp.MustCompile("`([^`\n]+)`")
)

// inline は太字とコードの記法だけを端末の装飾にする。
// 入れ子で外側の装飾が消えないよう、全リセットではなく属性ごとの解除を使う。
func inline(s string) string {
	s = boldMark.ReplaceAllString(s, "\x1b[1m${1}\x1b[22m")
	return codeMark.ReplaceAllString(s, "\x1b[38;2;183;154;208m${1}\x1b[39m")
}

// plain は写す文に記号が混ざらないよう、記法を外す。
func plain(s string) string {
	return codeMark.ReplaceAllString(boldMark.ReplaceAllString(s, "${1}"), "${1}")
}

const maxInputRows = 10

// inputRows は折り返しを含めた入力欄の行数を返す。
func inputRows(value string, width int) int {
	rows := 0
	for line := range strings.SplitSeq(value, "\n") {
		// 行末のカーソル 1 文字分を足して数える。
		rows += lipgloss.Height(lipgloss.NewStyle().Width(max(width, 1)).Render(line + "_"))
	}
	return min(rows, maxInputRows)
}
