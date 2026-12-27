package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"math"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"golang.org/x/term"
)

type viewer struct {
	number     int // 直前に切り替えた画面番号
	numberAt   time.Time
	ctx        context.Context
	pane, file string
	info       graphicsInfo
	zoom       float64
	vpW, vpH   int
	cols, rows int // rows はステータスバーを除いた描画行数
	label      string
}

// 画面遷移のアニメーション後の状態を反映するための撮り直し間隔。
const settleDelay = 400 * time.Millisecond

// herdr の socket は 1 行 1 MiB までで、超えると接続が切れる。
const maxPNG = 700 << 10

func runView(args []string) (err error) {
	fs := flag.NewFlagSet("view", flag.ContinueOnError)
	ready := fs.String("ready", "", "初回描画の成否を書き出すファイル")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// 呼び出し元の open が失敗理由を受け取れるようにする。
	reported := false
	report := func(status string) {
		if *ready == "" || reported {
			return
		}
		reported = true
		tmp := *ready + ".tmp"
		if os.WriteFile(tmp, []byte(status), 0o600) == nil {
			_ = os.Rename(tmp, *ready)
		}
	}
	defer func() {
		if err != nil {
			report("error: " + err.Error())
		}
	}()

	if fs.NArg() != 1 {
		return errors.New("usage: herdr-preview view <file.html>")
	}
	file, err := htmlFile(fs.Arg(0))
	if err != nil {
		return err
	}
	pane := os.Getenv("HERDR_PANE_ID")
	if pane == "" {
		return errors.New("HERDR_PANE_ID が未設定です")
	}
	info, err := paneGraphicsInfo(pane)
	if err != nil {
		return err
	}

	sigs := make(chan os.Signal, 8)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGWINCH)
	defer signal.Stop(sigs)

	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return fmt.Errorf("端末ではありません: %w", err)
	}
	defer func() { _ = term.Restore(fd, state) }()
	fmt.Print("\x1b[?1049h\x1b[?25l\x1b[2J\x1b[?1000h\x1b[?1006h")
	defer fmt.Print("\x1b[?1006l\x1b[?1000l\x1b[?25h\x1b[?1049l")

	opts := chromedp.DefaultExecAllocatorOptions[:]
	if bin := os.Getenv("HERDR_PREVIEW_CHROME"); bin != "" {
		opts = append(opts, chromedp.ExecPath(bin))
	}
	alloc, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()
	ctx, cancel := chromedp.NewContext(alloc)
	defer cancel()

	v := &viewer{ctx: ctx, pane: pane, file: file, info: info, zoom: 1}
	defer func() {
		_ = rpc("pane.graphics.clear", map[string]any{"pane_id": pane, "layer_id": layerID}, nil)
	}()

	if err := chromedp.Do(ctx); err != nil {
		return fmt.Errorf("ブラウザ (Chrome) を起動できません: %w", err)
	}
	if err := v.resize(); err != nil {
		return err
	}
	if err := v.run(chromedp.Navigate(fileURL(file))); err != nil {
		return fmt.Errorf("ページを開けません: %w", err)
	}
	if err := v.render(1); err != nil {
		return err
	}
	report("ok")

	input := make(chan string, 64)
	go func() {
		defer close(input)
		buf := make([]byte, 4096)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				input <- string(buf[:n])
			}
			if err != nil {
				return
			}
		}
	}()

	// 置き換え保存でも追えるよう、監視は更新時刻のポーリングにする。
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	mtime := modTime(file)
	settle := time.After(settleDelay)
	pending := ""

	for {
		var step error
		select {
		case s, ok := <-input:
			if !ok {
				return nil
			}
			// 描画中に溜まった入力はまとめて適用し、撮影は 1 回にする。
			for len(input) > 0 {
				s += <-input
			}
			var events []event
			events, pending = parseInput(pending + s)
			for _, ev := range events {
				if ev.act == actQuit {
					return nil
				}
				if step = v.apply(ev); step != nil {
					break
				}
			}
			if step == nil {
				step = v.render(0.5)
			}
			settle = time.After(settleDelay)
		case <-settle:
			step = v.render(1)
		case sig := <-sigs:
			if sig != syscall.SIGWINCH {
				return nil
			}
			if step = v.resize(); step == nil {
				step = v.render(1)
			}
		case <-tick.C:
			t := modTime(file)
			if t.IsZero() || t.Equal(mtime) {
				continue
			}
			mtime = t
			if step = v.reloadSource(); step == nil {
				step = v.render(1)
			}
			settle = time.After(settleDelay)
		}
		if step != nil {
			v.status("ERR: " + step.Error())
		}
	}
}

func fileURL(file string) string {
	return (&url.URL{Scheme: "file", Path: file}).String()
}

// reloadSource はページが別の URL へ遷移していても、指定ファイルの保存内容を表示する。
func (v *viewer) reloadSource() error {
	href, err := query[string](v, "location.href")
	if err != nil {
		return err
	}
	if u, err := url.Parse(href); err != nil || u.Scheme != "file" || u.Path != v.file {
		return v.run(chromedp.Navigate(fileURL(v.file)))
	}
	return v.run(chromedp.Reload())
}

func modTime(file string) time.Time {
	st, err := os.Stat(file)
	if err != nil {
		return time.Time{}
	}
	return st.ModTime()
}

func (v *viewer) run(steps ...chromedp.Action[chromedp.Void]) error {
	ctx, cancel := context.WithTimeout(v.ctx, 15*time.Second)
	defer cancel()
	return chromedp.Do(ctx, steps...)
}

// query は表示中のページで固定の JavaScript を実行して結果を返す。
func query[T any](v *viewer, js string) (T, error) {
	ctx, cancel := context.WithTimeout(v.ctx, 15*time.Second)
	defer cancel()
	return chromedp.Run(ctx, chromedp.Evaluate[T](js))
}

func (v *viewer) script(js string) error {
	_, err := query[chromedp.Void](v, js)
	return err
}

func (v *viewer) resize() error {
	cols, rows, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return err
	}
	if info, err := paneGraphicsInfo(v.pane); err == nil {
		v.info = info
	}
	v.cols, v.rows = cols, max(5, rows-1)
	fmt.Print("\x1b[2J")
	return v.setViewport()
}

func (v *viewer) setViewport() error {
	v.vpW, v.vpH = viewportSize(v.cols, v.rows, v.info.CellW, v.info.CellH, v.zoom)
	// herdr 0.8.2 はペインより大きい画像を縮小せず切り落とすため、画素数をペイン以下に保つ。
	dpr := math.Min(float64(v.cols*v.info.CellW)/float64(v.vpW), float64(v.rows*v.info.CellH)/float64(v.vpH))
	return v.run(chromedp.EmulateViewport(int64(v.vpW), int64(v.vpH), chromedp.EmulateScale(dpr)))
}

func (v *viewer) apply(ev event) error {
	switch ev.act {
	case actScroll:
		return v.script(fmt.Sprintf("window.scrollBy(0,%d)", ev.n))
	case actPage:
		return v.script(fmt.Sprintf("window.scrollBy(0,%d*Math.round(document.documentElement.clientHeight*0.75))", ev.n))
	case actTop:
		return v.script("window.scrollTo(0,0)")
	case actBottom:
		return v.script("window.scrollTo(0,document.documentElement.scrollHeight)")
	case actView:
		_, err := v.selectView(ev.n + 1)
		return err
	case actTheme:
		return v.script(`document.querySelector('[data-theme-toggle]')?.click()`)
	case actZoomIn:
		v.zoom = math.Min(2, v.zoom+0.15)
		return v.setViewport()
	case actZoomOut:
		v.zoom = math.Max(0.5, v.zoom-0.15)
		return v.setViewport()
	case actZoomReset:
		// 0 は画面番号の続き(10 など)として使えないときだけズームを戻す。
		if ok, err := v.selectView(0); ok || err != nil {
			return err
		}
		v.zoom = 1
		return v.setViewport()
	case actReload:
		return v.run(chromedp.Reload())
	case actClick:
		if x, y, ok := toViewport(ev.col, ev.row, v.cols, v.rows, v.vpW, v.vpH); ok {
			return v.run(chromedp.MouseClickXY(x, y), chromedp.Sleep(80*time.Millisecond))
		}
	}
	return nil
}

const (
	viewSelector = "[data-view], .cbtn, .screen-btn, [data-screen], .tab-btn"
	// digitWindow 内に続けて打った数字は 1 つの画面番号にまとめる。
	digitWindow = time.Second
)

// selectView は数字キーに対応する画面へ切り替え、切り替えたかを返す。
func (v *viewer) selectView(digit int) (bool, error) {
	count, err := query[int](v, fmt.Sprintf("document.querySelectorAll('%s').length", viewSelector))
	if err != nil {
		return false, err
	}
	prev := v.number
	if time.Since(v.numberAt) > digitWindow {
		prev = 0
	}
	n := viewNumber(prev, digit, count)
	if n == 0 {
		return false, nil
	}
	v.number, v.numberAt = n, time.Now()
	label, err := query[string](v, fmt.Sprintf(`(()=>{const b=document.querySelectorAll('%s')[%d];
b.click();return (b.textContent||'').trim()})()`, viewSelector, n-1))
	if err != nil {
		return false, err
	}
	if label != "" {
		v.label = label
	}
	return true, nil
}

// viewNumber は直前の番号 prev に digit を続けた画面番号を返す。該当がなければ 0。
func viewNumber(prev, digit, count int) int {
	if n := prev*10 + digit; prev > 0 && n <= count {
		return n
	}
	if digit > 0 && digit <= count {
		return digit
	}
	return 0
}

func (v *viewer) capture(sharp float64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(v.ctx, 15*time.Second)
	defer cancel()
	var png []byte
	// 出力だけを縮める。DPR を変えると解像度条件の CSS が切り替わり、スクロール位置がずれる。
	clip := page.Viewport{Width: float64(v.vpW), Height: float64(v.vpH), Scale: sharp}
	// 圧縮率より速度を優先する。指定しないと撮影だけで 1 回 250 ms かかる。
	fast := true
	err := chromedp.Do(ctx, chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		// ページの変数に隠されないよう、スクロール位置は JS を使わずに取る。
		m, err := cdp.Call(ctx, t, page.GetLayoutMetrics, cdp.Empty{})
		if err != nil {
			return err
		}
		clip.X, clip.Y = m.CSSVisualViewport.PageX, m.CSSVisualViewport.PageY
		shot, err := cdp.Call(ctx, t, page.CaptureScreenshot, page.CaptureScreenshotParams{Format: page.CaptureScreenshotFormatPng, OptimizeForSpeed: &fast, Clip: &clip})
		png = shot.Data
		return err
	}))
	return png, err
}

func (v *viewer) send(png []byte) error {
	if len(png) < 24 {
		return errors.New("スクリーンショットが空です")
	}
	return rpc("pane.graphics.set", map[string]any{
		"pane_id":      v.pane,
		"layer_id":     layerID,
		"format":       "png",
		"image_width":  binary.BigEndian.Uint32(png[16:20]),
		"image_height": binary.BigEndian.Uint32(png[20:24]),
		"data_base64":  base64.StdEncoding.EncodeToString(png),
		"placement":    map[string]any{"viewport_col": 0, "viewport_row": 1, "grid_cols": v.cols, "grid_rows": v.rows},
		"z_index":      1,
	}, nil)
}

// render は sharp の解像度で撮って送る。操作中は送信を速くするため半分にする。
func (v *viewer) render(sharp float64) error {
	for {
		png, err := v.capture(sharp)
		if err != nil {
			return err
		}
		if len(png) <= maxPNG {
			err = v.send(png)
			if err == nil {
				break
			}
			if !strings.Contains(err.Error(), "image_too_large") {
				return err
			}
		}
		// 収まるまで解像度を半分にして撮り直す。
		if sharp <= 0.125 {
			return fmt.Errorf("画面が大きすぎて送れません (%d KiB)", len(png)>>10)
		}
		sharp /= 2
	}
	pct, err := query[int](v, `(()=>{const d=document.scrollingElement,m=d.scrollHeight-d.clientHeight;return m>0?Math.round(d.scrollTop/m*100):0})()`)
	if err != nil {
		return err
	}
	v.status(fmt.Sprintf("%d%%", pct))
	return nil
}

func (v *viewer) status(extra string) {
	label := ""
	if v.label != "" {
		label = " [" + v.label + "]"
	}
	text := sanitize(fmt.Sprintf(" PREVIEW: %s%s | %s | %d%% zoom | j/k scroll  0-9 view  t theme  +/- zoom  r reload  q quit",
		filepath.Base(v.file), label, extra, int(math.Round(v.zoom*100))))
	r := []rune(text)
	if len(r) > v.cols {
		r = r[:max(0, v.cols)]
	}
	fmt.Printf("\x1b[1;1H\x1b[7m%s%s\x1b[0m", string(r), strings.Repeat(" ", max(0, v.cols-len(r))))
}
