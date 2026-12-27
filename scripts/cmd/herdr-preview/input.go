package main

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

type action int

const (
	actQuit action = iota
	actScroll
	actPage
	actTop
	actBottom
	actView
	actTheme
	actZoomIn
	actZoomOut
	actZoomReset
	actReload
	actClick
)

type event struct {
	act      action
	n        int // スクロール量(px)、ページ方向、画面番号
	col, row int // 1 始まりの端末座標
}

var sgrMouse = regexp.MustCompile(`^\x1b\[<(\d+);(\d+);(\d+)([Mm])`)

var (
	escSeq     = regexp.MustCompile(`^\x1b(\[[0-?]*[ -/]*[@-~]|O.)`)
	escPartial = regexp.MustCompile(`^\x1b(O|\[[0-?]*[ -/]*)?$`)
)

var sequences = []struct {
	seq string
	ev  event
}{
	{"\x1b[A", event{act: actScroll, n: -160}},
	{"\x1b[B", event{act: actScroll, n: 160}},
	{"\x1b[5~", event{act: actPage, n: -1}},
	{"\x1b[6~", event{act: actPage, n: 1}},
	{"\x1b[H", event{act: actTop}},
	{"\x1b[F", event{act: actBottom}},
	{"q", event{act: actQuit}},
	{"\x03", event{act: actQuit}},
	{"j", event{act: actScroll, n: 160}},
	{"k", event{act: actScroll, n: -160}},
	{"d", event{act: actPage, n: 1}},
	{" ", event{act: actPage, n: 1}},
	{"u", event{act: actPage, n: -1}},
	{"g", event{act: actTop}},
	{"G", event{act: actBottom}},
	{"1", event{act: actView, n: 0}},
	{"2", event{act: actView, n: 1}},
	{"3", event{act: actView, n: 2}},
	{"4", event{act: actView, n: 3}},
	{"5", event{act: actView, n: 4}},
	{"6", event{act: actView, n: 5}},
	{"7", event{act: actView, n: 6}},
	{"8", event{act: actView, n: 7}},
	{"9", event{act: actView, n: 8}},
	{"t", event{act: actTheme}},
	{"+", event{act: actZoomIn}},
	{"=", event{act: actZoomIn}},
	{"-", event{act: actZoomOut}},
	{"0", event{act: actZoomReset}},
	{"r", event{act: actReload}},
}

// parseInput は届いた入力をすべて取り出し、途中で切れた ESC 列を rest に返す。
func parseInput(s string) (out []event, rest string) {
next:
	for s != "" {
		if m := sgrMouse.FindStringSubmatch(s); m != nil {
			s = s[len(m[0]):]
			btn, _ := strconv.Atoi(m[1])
			col, _ := strconv.Atoi(m[2])
			row, _ := strconv.Atoi(m[3])
			switch {
			case btn == 64:
				out = append(out, event{act: actScroll, n: -140})
			case btn == 65:
				out = append(out, event{act: actScroll, n: 140})
			case btn == 0 && m[4] == "M":
				out = append(out, event{act: actClick, col: col, row: row})
			}
			continue
		}
		if escPartial.MatchString(s) {
			return out, s
		}
		for _, q := range sequences {
			if strings.HasPrefix(s, q.seq) {
				out = append(out, q.ev)
				s = s[len(q.seq):]
				continue next
			}
		}
		// 未対応の ESC 列は、中の数字をキーと解釈しないよう丸ごと捨てる。
		if seq := escSeq.FindString(s); seq != "" {
			s = s[len(seq):]
			continue
		}
		s = s[1:]
	}
	return out, ""
}

// toViewport は端末セル座標をページ座標へ変換する。1 行目はステータスバー。
func toViewport(col, row, cols, viewRows, vpW, vpH int) (float64, float64, bool) {
	if row <= 1 || cols <= 0 || viewRows <= 0 {
		return 0, 0, false
	}
	x := math.Round((float64(col) - 0.5) / float64(cols) * float64(vpW))
	y := math.Round((float64(row) - 1.5) / float64(viewRows) * float64(vpH))
	return x, y, true
}

func viewportSize(cols, viewRows, cellW, cellH int, zoom float64) (int, int) {
	const dpr = 2
	w := int(math.Round(float64(cols*cellW) / (dpr * zoom)))
	h := int(math.Round(float64(viewRows*cellH) / (dpr * zoom)))
	return max(320, w), max(240, h)
}
