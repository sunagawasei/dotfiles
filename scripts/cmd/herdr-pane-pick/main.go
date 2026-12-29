// herdr-pane-pick は、フォーカス中のペインと fzf で選んだペインを入れ替える。
package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type pane struct {
	ID            string `json:"pane_id"`
	TabID         string `json:"tab_id"`
	Label         string `json:"label"`
	Agent         string `json:"agent"`
	TerminalTitle string `json:"terminal_title_stripped"`
}

func main() {
	if err := run(); err != nil {
		// popup は終了と同時に閉じるので、読めるように入力を待つ
		fmt.Fprintf(os.Stderr, "herdr-pane-pick: %v\nEnter で閉じる", err)
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		os.Exit(1)
	}
}

func run() error {
	ws, src := os.Getenv("HERDR_ACTIVE_WORKSPACE_ID"), os.Getenv("HERDR_ACTIVE_PANE_ID")
	if ws == "" || src == "" {
		return errors.New("キー割り当てから起動してください")
	}
	panes, err := listPanes(ws)
	if err != nil {
		return err
	}
	current, others, ok := split(panes, src)
	if !ok {
		return fmt.Errorf("ペイン %s が見つかりません", src)
	}
	if len(others) == 0 {
		return errors.New("この workspace に入れ替え先のペインがありません")
	}
	dst, ok, err := choose(current, others)
	if err != nil || !ok {
		return err
	}
	for _, args := range swapCommands(ws, current, dst) {
		if _, err := herdr(args...); err != nil {
			return err
		}
	}
	return nil
}

func herdr(args ...string) ([]byte, error) {
	cmd := exec.Command(cmp.Or(os.Getenv("HERDR_BIN_PATH"), "herdr"), args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("herdr %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func listPanes(ws string) ([]pane, error) {
	out, err := herdr("pane", "list", "--workspace", ws)
	if err != nil {
		return nil, err
	}
	var res struct {
		Result struct {
			Panes []pane `json:"panes"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, fmt.Errorf("pane list の解析: %w", err)
	}
	return res.Result.Panes, nil
}

func split(panes []pane, src string) (current pane, others []pane, ok bool) {
	for _, p := range panes {
		if p.ID == src {
			current, ok = p, true
		} else {
			others = append(others, p)
		}
	}
	return current, others, ok
}

// processName はラベルもエージェント名もないペインの表示名を返す。
func processName(id string) string {
	out, err := herdr("pane", "process-info", "--pane", id)
	if err != nil {
		return ""
	}
	var res struct {
		Result struct {
			Info struct {
				Processes []struct {
					Name string `json:"name"`
				} `json:"foreground_processes"`
			} `json:"process_info"`
		} `json:"result"`
	}
	if json.Unmarshal(out, &res) != nil || len(res.Result.Info.Processes) == 0 {
		return ""
	}
	return res.Result.Info.Processes[0].Name
}

func name(p pane) string {
	if n := cmp.Or(p.Label, p.Agent); n != "" {
		return n
	}
	return cmp.Or(processName(p.ID), p.ID)
}

func line(p pane, n, currentTab string) string {
	where := "別タブ"
	if p.TabID == currentTab {
		where = "表示中(位置を交換)"
	}
	// タイトルは端末側が自由に設定できるので、区切り文字と改行を落とす
	title := strings.Join(strings.Fields(p.TerminalTitle), " ")
	return fmt.Sprintf("%s\t%s\t%s\t%s", p.ID, n, where, title)
}

func choose(current pane, others []pane) (pane, bool, error) {
	var input strings.Builder
	for _, p := range others {
		fmt.Fprintln(&input, line(p, name(p), current.TabID))
	}
	cmd := exec.Command("fzf", "--delimiter=\t", "--with-nth=2..", "--prompt="+name(current)+" と入れ替え> ")
	cmd.Stdin = strings.NewReader(input.String())
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	// 1 は該当なし、130 は Esc での中止
	if errors.As(err, &exit) && (exit.ExitCode() == 1 || exit.ExitCode() == 130) {
		return pane{}, false, nil
	}
	if err != nil {
		return pane{}, false, fmt.Errorf("fzf: %w", err)
	}
	id, _, _ := strings.Cut(string(out), "\t")
	for _, p := range others {
		if p.ID == id {
			return p, true, nil
		}
	}
	return pane{}, false, nil
}

// swapCommands は入れ替えに使う herdr の引数列を返す。
// pane swap はタブをまたげないため、別タブの場合は呼び寄せてから元のペインを退避する。
func swapCommands(ws string, current, dst pane) [][]string {
	if current.TabID == dst.TabID {
		return [][]string{{"pane", "swap", "--source-pane", current.ID, "--target-pane", dst.ID}}
	}
	return [][]string{
		{"pane", "move", dst.ID, "--tab", current.TabID, "--target-pane", current.ID, "--split", "right", "--focus"},
		{"pane", "move", current.ID, "--new-tab", "--workspace", ws, "--label", "stash", "--no-focus"},
	}
}
