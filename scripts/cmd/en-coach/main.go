// en-coach は Herdr の popup で、エージェントに送る英語を写本しながら組み立てる。
package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type entry struct{ Who, Text string } // Who: agent, me, coach, sent

type state struct {
	Sample, Literal, Input string
	Other                  string // 今のモードではない方の書きかけ
	CursorModel            string // 直近の回答に使われたモデル
	Stash, OtherStash      string // 退避した書きかけ(Other と同じくモードごと)
	Copying                bool
	History                []entry
	Pending                *job
}

// 会話の抜粋を含むため、本人だけが読める場所に置く。
func stateDir() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		dir = filepath.Join(home, ".local/state")
	}
	dir = filepath.Join(dir, "en-coach")
	return dir, os.MkdirAll(dir, 0o700)
}

// 閉じても続きから始められるよう、セッションごとに保存する。
func statePath(dir string, t target) string {
	id := t.session
	if id == "" {
		id = "pane-" + strings.ReplaceAll(t.pane, ":", "-")
	}
	return filepath.Join(dir, "state-"+t.agent+"-"+filepath.Base(id)+".json")
}

type model struct {
	dir         string
	t           target
	ctx         string
	st          state
	in          textarea.Model
	vp          viewport.Model
	note        string
	confirm     bool
	frame, w, h int
}

type tick struct{}

func every() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(time.Time) tea.Msg { return tick{} })
}

func (m model) Init() tea.Cmd { return tea.Batch(textarea.Blink, every()) }

func (m model) save() {
	m.st.Input = m.in.Value()
	// 保存に失敗しても画面の操作は続ける。
	_ = writeJSON(statePath(m.dir, m.t), m.st)
}

func (m *model) add(who, text string) {
	m.st.History = last(append(m.st.History, entry{who, text}), 200)
}

// 配色は Ghost Visor。スピナー、角丸カード、光が流れる文字は benjilx/cli-kit (MIT, © 2026 Ben Gordon) の表現を移した。
var (
	cyan   = lipgloss.Color("#58CAF8")
	violet = lipgloss.Color("#B79AD0")
	dimC   = lipgloss.Color("#9E97B8")
	dim    = lipgloss.NewStyle().Foreground(dimC)
	frames = []string{"◌", "○", "◎", "◉", "◉", "◎", "○", "◌"}
)

func shimmer(text string, frame int) string {
	r := []rune(text)
	c := frame%(len(r)+24) - 4
	var b strings.Builder
	for i, ch := range r {
		col := violet
		if d := i - c; d >= -1 && d <= 1 {
			col = lipgloss.Color("#F8FCFD")
		} else if d >= -3 && d <= 3 {
			col = cyan
		}
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(col).Render(string(ch)))
	}
	return b.String()
}

func card(title, text string, color lipgloss.Color, width int) string {
	st := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(color).Padding(0, 1)
	// 短い発言は吹き出しを縮める。
	if lipgloss.Width(text)+2 > width {
		st = st.Width(width)
	}
	return lipgloss.NewStyle().Foreground(color).Bold(true).Render(title) + "\n" + st.Render(text)
}

// 自分の発言は右、コーチとエージェントは左に出す。
func (m model) chat() string {
	bw := max(m.w*7/10, 24)
	var out []string
	for _, e := range m.st.History {
		title, color, right := "◎ コーチ", cyan, false
		switch e.Who {
		case "agent":
			title, color = "⏺ "+m.t.agent+"(直近の返信)", dimC
		case "me":
			title, color, right = "あなた", violet, true
		case "sent":
			title, color, right = "➤ あなた → "+m.t.agent+" に送信", violet, true
		}
		text := e.Text
		if !right {
			text = inline(text)
		}
		c := card(title, text, color, bw)
		if right {
			block := lipgloss.JoinVertical(lipgloss.Right, strings.Split(c, "\n")[0], strings.Join(strings.Split(c, "\n")[1:], "\n"))
			c = lipgloss.PlaceHorizontal(m.w, lipgloss.Right, block)
		}
		out = append(out, c)
	}
	return strings.Join(out, "\n")
}

func (m model) sampleBox() string {
	if m.st.Sample == "" {
		return ""
	}
	text := lipgloss.NewStyle().Foreground(cyan).Bold(true).Width(m.w - 4).Render(m.st.Sample)
	if m.st.Literal != "" {
		text += "\n" + dim.Width(m.w-4).Render("直訳: "+m.st.Literal)
	}
	return lipgloss.NewStyle().Border(lipgloss.ThickBorder(), false, false, false, true).BorderForeground(cyan).PaddingLeft(1).Render(text)
}

// 見本の高さに合わせて会話欄を伸び縮みさせる。
func (m *model) layout() {
	if m.w == 0 {
		return
	}
	m.in.SetWidth(m.w - 4)
	rows := inputRows(m.in.Value(), m.in.Width())
	m.in.SetHeight(rows)
	used := rows + 6 // 見出し、入力欄のラベルと枠、状態とキー
	if s := m.sampleBox(); s != "" {
		used += lipgloss.Height(s) + 1
	}
	bottom := m.vp.AtBottom()
	m.vp.Width, m.vp.Height = m.w, max(m.h-used, 3)
	m.vp.SetContent(m.chat())
	if bottom {
		m.vp.GotoBottom()
	}
}

const contextMessages = 8

func recent(t target) []string { return last(messages(transcript(t)), contextMessages) }

// showLatest はエージェントの直近の返信を、まだ出していなければ会話に足す。
func (m *model) showLatest(msgs []string) {
	for _, msg := range slices.Backward(msgs) {
		text, ok := strings.CutPrefix(msg, "assistant: ")
		if !ok {
			continue
		}
		if r := []rune(text); len(r) > 300 {
			text = "…" + string(r[len(r)-300:])
		}
		prev := ""
		for _, e := range m.st.History {
			if e.Who == "agent" {
				prev = e.Text
			}
		}
		if prev != text {
			m.add("agent", text)
		}
		return
	}
}

// reset は会話と見本を捨て、文脈を読み直して開いた直後の状態に戻す。
func (m *model) reset(msgs []string) {
	m.st, m.note = state{}, ""
	m.in.Reset()
	m.ctx = strings.Join(msgs, "\n")
	m.showLatest(msgs)
}

// setMode は聞く欄と写本欄を切り替える。書きかけはそれぞれ残す。
func (m *model) setMode(copying bool) {
	if copying == m.st.Copying {
		return
	}
	other := m.st.Other
	m.st.Other = m.in.Value()
	m.in.SetValue(other)
	m.st.Stash, m.st.OtherStash = m.st.OtherStash, m.st.Stash
	m.st.Copying = copying
}

// stash は書きかけを退避する。入力欄が空なら戻し、両方にあれば入れ替える。
func (m *model) stash() {
	v := m.st.Stash
	m.st.Stash = m.in.Value()
	m.in.SetValue(v)
}

// send は text をエージェントに送り、聞く欄の書きかけだけを残す。
func (m model) send(text string) (tea.Model, tea.Cmd) {
	if out, err := herdr("agent", "prompt", m.t.pane, text); err != nil {
		m.note = "送信失敗: " + string(out)
		return m, nil
	}
	m.add("sent", text)
	m.setMode(false)
	m.st.Sample, m.st.Literal, m.st.Other, m.st.OtherStash = "", "", "", ""
	m.save()
	return m, tea.Quit
}

// submit は自分の発言を会話に足し、問い合わせを始める。
func (m model) submit(kind, said, text string) (tea.Model, tea.Cmd) {
	var h []string
	for _, e := range last(m.st.History, 10) {
		if e.Who != "agent" {
			h = append(h, e.Who+": "+e.Text)
		}
	}
	p := fmt.Sprintf("<agent_conversation>\n%s\n</agent_conversation>\n<coach_chat>\n%s\n</coach_chat>\n<current_sample>\n%s\n</current_sample>\n<%s>\n%s\n</%s>",
		m.ctx, strings.Join(h, "\n"), m.st.Sample, kind, text, kind)
	j, err := startJob(m.dir, kind, p)
	if err != nil {
		m.note = "失敗: " + err.Error()
		return m, nil
	}
	m.add("me", said)
	m.st.Pending = j
	m.layout()
	m.vp.GotoBottom()
	m.save()
	return m, nil
}

func (m *model) receive(kind string, r result) {
	m.st.Pending = nil
	m.st.CursorModel = cmp.Or(r.Model, m.st.CursorModel)
	if r.Error != "" {
		m.note = "失敗: " + r.Error
		m.save()
		return
	}
	sample, rest := split(r.Text, "sample")
	literal, rest := split(rest, "literal")
	// タグを抜いた跡の空行を詰める。
	rest = strings.TrimSpace(blankRun.ReplaceAllString(rest, "\n\n"))
	// 確認の返答や同じ見本では、書きかけの写本を消さない。
	if kind != "check" && sample != "" && plain(sample) != m.st.Sample {
		m.st.Sample, m.st.Literal = plain(sample), plain(literal)
		m.setMode(true)
		// 前の見本の写本は使えないので消す。
		m.in.Reset()
		m.st.Stash = ""
		rest = strings.TrimSpace("見本を下に出したよ。\n" + rest)
	}
	if rest != "" {
		m.add("coach", rest)
	}
	m.layout()
	m.vp.GotoBottom()
	m.save()
}

// Update は入力のたびに入力欄の高さを行数に合わせる。
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// 低いまま改行すると先頭行がスクロールで隠れるため、処理中は上限まで広げておく。
	if _, ok := msg.(tea.KeyMsg); ok {
		m.in.SetHeight(maxInputRows)
	}
	next, cmd := m.update(msg)
	n := next.(model)
	n.layout()
	return n, cmd
}

func (m model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tick:
		m.frame++
		if p := m.st.Pending; p != nil && m.w > 0 {
			if r, ok := p.poll(m.dir); ok {
				m.receive(p.Kind, r)
			}
		}
		return m, every()
	case tea.WindowSizeMsg:
		m.w, m.h = v.Width, v.Height
		m.layout()
		m.vp.GotoBottom()
		return m, nil
	case tea.MouseMsg:
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		k := v.String()
		if k != "ctrl+y" {
			if m.confirm {
				m.note = ""
			}
			m.confirm = false
		}
		switch k {
		case "esc", "ctrl+c":
			m.save()
			return m, tea.Quit
		case "pgup", "ctrl+u":
			m.vp.HalfPageUp()
			return m, nil
		case "pgdown", "ctrl+d":
			m.vp.HalfPageDown()
			return m, nil
		case "ctrl+n":
			m.reset(recent(m.t))
			m.layout()
			m.save()
			return m, nil
		case "ctrl+q":
			m.setMode(!m.st.Copying && m.st.Sample != "")
			m.save()
			return m, nil
		case "ctrl+y":
			if m.st.Sample == "" {
				return m, nil
			}
			if !m.confirm {
				m.confirm, m.note = true, "もう一度 ^Y で見本を "+m.t.agent+" に送信"
				return m, nil
			}
			return m.send(m.st.Sample)
		case "ctrl+z":
			m.stash()
			m.save()
			return m, nil
		case "enter":
			if m.st.Copying {
				m.in.InsertString("\n")
				m.save()
				return m, nil
			}
			text := strings.TrimSpace(m.in.Value())
			if m.st.Pending != nil || text == "" {
				return m, nil
			}
			// 退避した書きかけは、次の発言を送ったら戻す。
			m.in.Reset()
			if m.st.Stash != "" {
				m.stash()
			}
			return m.submit("request_or_question", text, text)
		case "ctrl+k":
			text := strings.TrimSpace(m.in.Value())
			if m.st.Pending != nil || text == "" || !m.st.Copying {
				return m, nil
			}
			return m.submit("check", "これで合ってる?\n"+text, text)
		case "ctrl+s":
			text := strings.TrimSpace(m.in.Value())
			if !m.st.Copying || text == "" {
				return m, nil
			}
			return m.send(text)
		}
	}
	var cmd tea.Cmd
	m.in, cmd = m.in.Update(msg)
	if _, ok := msg.(tea.KeyMsg); ok {
		m.note = ""
		m.save()
	}
	return m, cmd
}

func (m model) View() string {
	if m.w == 0 {
		return ""
	}
	s := shimmer("✦ 英語コーチ", m.frame) + dim.MaxWidth(max(m.w-12, 1)).Render(" → "+m.t.agent+"  ·  "+provider+" / "+cmp.Or(m.st.CursorModel, modelAlias)+" / effort "+effort) + "\n" + m.vp.View() + "\n"
	if box := m.sampleBox(); box != "" {
		s += dim.Render("写す見本") + "\n" + box + "\n"
	}
	label, color, keys := "聞く(日本語 OK)", violet, "Enter 送る  ^J 改行"
	if m.st.Copying {
		label, color, keys = "写本", cyan, "Enter 改行  ^K 確認  ^S 送信"
	}
	if m.st.Sample != "" {
		keys += "  ^Y 見本を送る"
	}
	s += lipgloss.NewStyle().Foreground(color).Bold(true).Render("❯ "+label) + "\n"
	s += lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(color).Width(m.w-2).Render(m.in.View()) + "\n"
	status := m.note
	if m.st.Pending != nil {
		status = lipgloss.NewStyle().Foreground(cyan).Render(frames[m.frame%len(frames)]) + " " + shimmer("考え中…", m.frame*2)
	}
	if m.st.Stash != "" {
		status = strings.TrimSpace(status + "  " + dim.Render("退避中(^Z で戻す)"))
	}
	return s + status + "\n" + dim.MaxWidth(m.w).Render(keys+"  ^Z 退避  ^Q 切替  ^U/^D 履歴  ^N 新規  Esc 閉じる")
}

func main() {
	check := flag.Bool("context", false, "文脈の件数だけ表示")
	pane := flag.String("pane", os.Getenv("HERDR_ACTIVE_PANE_ID"), "送信先 pane")
	worker := flag.String("worker", "", "内部用: 回答を取得する job のパス")
	flag.Parse()
	if *worker != "" {
		if err := runWorker(*worker); err != nil {
			os.Exit(1)
		}
		return
	}
	t, err := findTarget(*pane)
	if err == nil && t.agent == "" {
		err = fmt.Errorf("pane %s でエージェントが動いていません", t.pane)
	}
	if err != nil {
		fail(err)
	}
	dir, err := stateDir()
	if err != nil {
		fail(err)
	}
	msgs := recent(t)
	if *check {
		fmt.Printf("agent=%s messages=%d\n", t.agent, len(msgs))
		return
	}
	in := textarea.New()
	in.ShowLineNumbers, in.CharLimit, in.Prompt = false, 0, ""
	in.SetHeight(1)
	in.FocusedStyle.CursorLine = lipgloss.NewStyle()
	in.KeyMap.InsertNewline = key.NewBinding(key.WithKeys("ctrl+j", "alt+enter"))
	in.Focus()
	m := model{t: t, dir: dir, ctx: strings.Join(msgs, "\n"), in: in, vp: viewport.New(80, 10)}
	if b, err := os.ReadFile(statePath(dir, t)); err == nil && json.Unmarshal(b, &m.st) == nil {
		m.in.SetValue(m.st.Input)
	}
	m.showLatest(msgs)
	if _, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// popup はプロセス終了と同時に閉じるので、エラーは Enter を待ってから終わる。
func fail(err error) {
	fmt.Println(err)
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	os.Exit(1)
}
