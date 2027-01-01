// alt は Herdr の pane で、エージェントに送る英語を添削してもらいながら組み立てる。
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
	CursorModel            string // 直近の回答に使われたモデル
	Stash                  string // 退避した書きかけ
	Copying                bool
	Hidden                 bool   // 英作文の答えに見えないよう、前の見本を隠す
	Writing                bool   // 英作文モード
	Intent                 string // 英作文で送りたい文(日本語)
	History                []entry
	Pending                *job
}

// 会話の抜粋を含むため、本人だけが読める場所に置く。
func stateDir() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		dir = filepath.Join(home, ".local/state")
	}
	dir = filepath.Join(dir, "alt")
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

// mode は入力欄の役割。保存済みの state を読めるよう、Writing などのフィールドから導く。
type mode int

const (
	modeAsk     mode = iota // 質問する
	modeIntent              // 英作文: 送りたい文を日本語で入れる
	modeEnglish             // 英作文: 英語で書く
	modeCopy                // 見本を写す
)

func (s state) mode() mode {
	switch {
	case s.Writing && s.Intent == "":
		return modeIntent
	case s.Writing:
		return modeEnglish
	case s.Copying:
		return modeCopy
	}
	return modeAsk
}

// sample は画面に出ていて送れる見本を返す。
func (s state) sample() string {
	if s.Writing && s.Hidden {
		return ""
	}
	return s.Sample
}

// english は入力欄の文が、エージェントに送れる英文かを返す。
func (m mode) english() bool { return m == modeEnglish || m == modeCopy }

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
		title, color, right := "◎ ALT", cyan, false
		switch e.Who {
		case "agent":
			title, color = "⏺ "+m.t.agent+" の返信", dimC
		case "me":
			title, color, right = "あなた", violet, true
		case "sent":
			title, color, right = "➤ "+m.t.agent+" に送ったよ", violet, true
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
	if m.st.sample() == "" {
		return ""
	}
	text := lipgloss.NewStyle().Foreground(cyan).Bold(true).Width(m.w - 4).Render(m.st.Sample)
	if m.st.Literal != "" {
		text += "\n" + dim.Width(m.w-4).Render("直訳 "+m.st.Literal)
	}
	return lipgloss.NewStyle().Border(lipgloss.ThickBorder(), false, false, false, true).BorderForeground(cyan).PaddingLeft(1).Render(text)
}

func (m model) intentBox() string {
	if m.st.mode() != modeEnglish {
		return ""
	}
	text := lipgloss.NewStyle().Foreground(violet).Width(m.w - 4).Render(m.st.Intent)
	return lipgloss.NewStyle().Border(lipgloss.ThickBorder(), false, false, false, true).BorderForeground(violet).PaddingLeft(1).Render(text)
}

// cycleMode は 質問 → 写す(見本があるとき) → 英作文 の順に切り替える。
func (m *model) cycleMode() {
	switch m.st.mode() {
	case modeIntent, modeEnglish:
		m.st.Writing, m.st.Copying = false, false
	case modeCopy:
		m.st.Writing, m.st.Copying = true, false
	case modeAsk:
		if m.st.Sample != "" {
			m.st.Copying = true
		} else {
			m.st.Writing = true
		}
	}
}

// 見本の高さに合わせて会話欄を伸び縮みさせる。
func (m *model) layout() {
	if m.w == 0 {
		return
	}
	m.in.SetWidth(m.w - 4)
	rows := inputRows(m.in.Value(), m.in.Width())
	m.in.SetHeight(rows)
	used := rows + 7 // 見出し、入力欄のラベルと枠、状態、キー(2 行まで)
	if s := m.sampleBox(); s != "" {
		used += lipgloss.Height(s) + 1
	}
	if s := m.intentBox(); s != "" {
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

// stash は書きかけを退避する。入力欄が空なら戻し、両方にあれば入れ替える。
func (m *model) stash() {
	v := m.st.Stash
	m.st.Stash = m.in.Value()
	m.in.SetValue(v)
}

// deleteLine はカーソルのある行を丸ごと消す。
func (m *model) deleteLine() {
	lines := strings.Split(m.in.Value(), "\n")
	row := min(m.in.Line(), len(lines)-1)
	lines = slices.Delete(lines, row, row+1)
	m.in.SetValue(strings.Join(lines, "\n"))
	for m.in.Line() > row {
		m.in.CursorUp()
	}
	m.in.CursorStart()
}

// send は text をエージェントに送る。写している途中の文は用済みなので消し、質問の書きかけは残す。
// run が false なら入力欄に入れるだけで、実行は本人に任せる。
func (m model) send(text string, run bool) (tea.Model, tea.Cmd) {
	args := []string{"agent", "prompt", m.t.pane, text}
	if !run {
		// 改行が Enter と解釈されないよう、貼り付けとして渡す。
		args = []string{"pane", "send-text", m.t.pane, "\x1b[200~" + text + "\x1b[201~"}
	}
	if out, err := herdr(args...); err != nil {
		m.note = "送れませんでした: " + string(out)
		return m, nil
	}
	m.add("sent", text)
	if m.st.mode().english() {
		m.in.Reset()
		m.st.Intent, m.st.Writing = "", false
	}
	m.st.Sample, m.st.Literal, m.st.Copying = "", "", false
	m.save()
	return m, tea.Quit
}

// submit は自分の発言を会話に足し、問い合わせを始める。
func (m model) submit(kind, said, text string) (tea.Model, tea.Cmd) {
	p := fmt.Sprintf("<agent_conversation>\n%s\n</agent_conversation>\n<coach_chat>\n%s\n</coach_chat>\n<current_sample>\n%s\n</current_sample>\n<%s>\n%s\n</%s>",
		m.ctx, coachChat(m.st.History), m.st.sample(), kind, text, kind)
	j, err := startJob(m.dir, kind, p)
	if err != nil {
		m.note = "問い合わせできませんでした: " + err.Error()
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
		m.note = "回答を取れませんでした: " + r.Error
		m.save()
		return
	}
	sample, rest := split(r.Text, "sample")
	literal, rest := split(rest, "literal")
	// タグを抜いた跡の空行を詰める。
	rest = strings.TrimSpace(blankRun.ReplaceAllString(rest, "\n\n"))
	// 確認の返答や同じ見本では、書きかけの写本を消さない。
	switch {
	case kind == "translate" && sample != "":
		// 直した英文は見せるだけで、自分の英文を直し続けられるようにする。
		m.st.Sample, m.st.Literal, m.st.Hidden = plain(sample), plain(literal), false
	case kind != "check" && sample != "" && plain(sample) != m.st.Sample:
		m.st.Sample, m.st.Literal, m.st.Hidden = plain(sample), plain(literal), false
		// 書きかけは消さない。
		m.st.Copying, m.st.Writing = true, false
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
		if k != "ctrl+n" {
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
		case "alt+k":
			m.vp.ScrollUp(1)
			return m, nil
		case "alt+j":
			m.vp.ScrollDown(1)
			return m, nil
		case "ctrl+x":
			m.deleteLine()
			m.save()
			return m, nil
		case "ctrl+n":
			if !m.confirm {
				m.confirm, m.note = true, "^N をもう一度押すと、会話と書きかけを消します"
				return m, nil
			}
			m.confirm = false
			m.reset(recent(m.t))
			m.layout()
			m.save()
			return m, nil
		case "ctrl+q":
			m.cycleMode()
			m.save()
			return m, nil
		case "ctrl+y":
			if m.st.sample() == "" {
				return m, nil
			}
			return m.send(m.st.sample(), false)
		case "ctrl+g":
			m.stash()
			m.save()
			return m, nil
		case "backspace":
			// 英文が空のときは、日本語の文を入力欄に戻して直せるようにする。
			if m.st.mode() == modeEnglish && m.in.Value() == "" {
				m.in.SetValue(m.st.Intent)
				m.st.Intent = ""
				m.save()
				return m, nil
			}
		case "enter":
			return m.enter()
		case "ctrl+k":
			return m.check()
		case "ctrl+s", "ctrl+o":
			text := strings.TrimSpace(m.in.Value())
			if !m.st.mode().english() || text == "" {
				return m, nil
			}
			return m.send(text, k == "ctrl+s")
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

// enter はモードごとに、質問する・日本語の文を決める・改行する。
func (m model) enter() (tea.Model, tea.Cmd) {
	text := strings.TrimSpace(m.in.Value())
	switch m.st.mode() {
	case modeIntent:
		if text != "" {
			m.st.Intent, m.st.Hidden = text, true
			m.in.Reset()
			m.save()
		}
	case modeEnglish, modeCopy:
		m.in.InsertString("\n")
		m.save()
	case modeAsk:
		if m.st.Pending != nil || text == "" {
			break
		}
		// 退避した書きかけは、次の発言を送ったら戻す。
		m.in.Reset()
		if m.st.Stash != "" {
			m.stash()
		}
		return m.submit("request_or_question", text, text)
	}
	return m, nil
}

// check は書いた英文を添削に出す。
func (m model) check() (tea.Model, tea.Cmd) {
	text := strings.TrimSpace(m.in.Value())
	if m.st.Pending != nil || text == "" {
		return m, nil
	}
	switch m.st.mode() {
	case modeEnglish:
		said := "添削して\n日本語: " + m.st.Intent + "\n英語: " + text
		return m.submit("translate", said, "japanese: "+m.st.Intent+"\nenglish: "+text)
	case modeCopy:
		return m.submit("check", "これで合ってる?\n"+text, text)
	}
	return m, nil
}

func (m model) View() string {
	if m.w == 0 {
		return ""
	}
	s := shimmer("✦ ALT", m.frame) + dim.MaxWidth(max(m.w-6, 1)).Render(" → "+m.t.agent+"  ·  "+provider+" / "+cmp.Or(m.st.CursorModel, modelAlias)+" / effort "+effort) + "\n" + m.vp.View() + "\n"
	if box := m.intentBox(); box != "" {
		s += dim.Render("送りたい文") + "\n" + box + "\n"
	}
	if box := m.sampleBox(); box != "" {
		s += dim.Render("見本") + "\n" + box + "\n"
	}
	const englishKeys = "Enter 改行  ^K 添削  ^O 入力欄へ  ^S 送信"
	var label, keys string
	color := violet
	switch m.st.mode() {
	case modeAsk:
		label, keys = "質問(日本語でOK)", "Enter 質問  ^J 改行"
	case modeIntent:
		label, keys = "英作文: 送りたい文を日本語で", "Enter 決定  ^J 改行"
	case modeEnglish:
		label, color, keys = "英作文: 英語で書く", cyan, englishKeys+"  空欄でBS 日本語を直す"
	case modeCopy:
		label, color, keys = "見本を写す", cyan, englishKeys
	}
	if m.st.sample() != "" {
		keys += "  ^Y 見本を入力欄へ"
	}
	s += lipgloss.NewStyle().Foreground(color).Bold(true).Render("❯ "+label) + "\n"
	s += lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(color).Width(m.w-2).Render(m.in.View()) + "\n"
	status := m.note
	if m.st.Pending != nil {
		status = lipgloss.NewStyle().Foreground(cyan).Render(frames[m.frame%len(frames)]) + " " + shimmer("考え中…", m.frame*2)
	}
	if m.st.Stash != "" {
		status = strings.TrimSpace(status + "  " + dim.Render("退避あり(^G で戻す)"))
	}
	return s + status + "\n" + dim.Width(m.w).Render(keys+"  ^X 行削除  ^G 退避  ^Q 質問→写す→英作文  M-j/k ^U/^D スクロール  ^N リセット  Esc 閉じる")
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
