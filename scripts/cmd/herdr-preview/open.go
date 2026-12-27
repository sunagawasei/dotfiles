package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const readyTimeout = 30 * time.Second

type paneInfo struct {
	Pane      string `json:"pane_id"`
	Tab       string `json:"tab_id"`
	Workspace string `json:"workspace_id"`
	Terminal  string `json:"terminal_id"`
}

func runOpen(args []string) error {
	fs := flag.NewFlagSet("open", flag.ContinueOnError)
	newWorkspace := fs.Bool("workspace", false, "別の workspace に開く(既定は同じ workspace の新しい tab)")
	keep := fs.Bool("keep", false, "前に開いたプレビューを閉じずに残す")
	pane := fs.String("pane", os.Getenv("HERDR_PANE_ID"), "呼び出し元の pane ID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: herdr-preview open [--workspace] [--keep] [--pane ID] <file.html>")
	}
	file, err := htmlFile(fs.Arg(0))
	if err != nil {
		return err
	}
	if *pane == "" {
		return errors.New("呼び出し元が Herdr の pane ではありません (HERDR_PANE_ID が未設定。--pane で指定してください)")
	}
	if _, err := paneGraphicsInfo(*pane); err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "herdr-preview-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	ready := filepath.Join(dir, "ready")

	out, err := herdrCLI("pane", "get", *pane)
	if err != nil {
		return err
	}
	var got struct {
		Result struct {
			Pane paneInfo `json:"pane"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &got); err != nil || got.Result.Pane.Workspace == "" {
		return fmt.Errorf("pane の workspace を特定できません: %s", out)
	}
	caller := got.Result.Pane

	label := "preview:" + filepath.Base(file)
	var create []string
	if *newWorkspace {
		create = []string{"workspace", "create", "--cwd", filepath.Dir(file), "--label", label, "--focus"}
	} else {
		create = []string{"tab", "create", "--workspace", caller.Workspace, "--cwd", filepath.Dir(file), "--label", label, "--focus"}
	}
	out, err = herdrCLI(create...)
	if err != nil {
		return err
	}
	var created struct {
		Result struct {
			RootPane paneInfo `json:"root_pane"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &created); err != nil || created.Result.RootPane.Pane == "" {
		return fmt.Errorf("作成した pane を特定できません: %s", out)
	}
	root := created.Result.RootPane

	// 後片付けの対象は自分が作った tab / workspace だけ。
	discard := func() {
		if *newWorkspace {
			_, _ = herdrCLI("workspace", "close", root.Workspace)
		} else {
			_, _ = herdrCLI("tab", "close", root.Tab)
		}
	}

	// q で抜けたら tab ごと閉じるために exit を続ける。
	cmd := fmt.Sprintf("%s view --ready %s %s; exit", shellQuote(self), shellQuote(ready), shellQuote(file))
	if bin := os.Getenv("HERDR_PREVIEW_CHROME"); bin != "" {
		cmd = "HERDR_PREVIEW_CHROME=" + shellQuote(bin) + " " + cmd
	}
	if _, err := herdrCLI("pane", "run", root.Pane, cmd); err != nil {
		discard()
		return err
	}
	for deadline := time.Now().Add(readyTimeout); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		b, err := os.ReadFile(ready)
		if err != nil {
			continue
		}
		if status := strings.TrimSpace(string(b)); status != "ok" {
			discard()
			return errors.New(status)
		}
		// 表示は成功しているので、後片付けの失敗は警告に留める。
		if err := replacePrevious(caller.Terminal, root.Terminal, *keep); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, "herdr-preview: 古いプレビューを閉じられません:", sanitize(err.Error()))
		}
		fmt.Printf("pane=%s tab=%s workspace=%s\n", root.Pane, root.Tab, root.Workspace)
		return nil
	}
	discard()
	return fmt.Errorf("%s 以内に初回描画が完了しませんでした", readyTimeout)
}

func htmlFile(arg string) (string, error) {
	file, err := filepath.Abs(arg)
	if err != nil {
		return "", err
	}
	// pane run は対話シェルへの打鍵になるため、引用では防げない制御文字を拒否する。
	if sanitize(file) != file {
		return "", fmt.Errorf("制御文字を含むパスは表示できません: %s", sanitize(file))
	}
	st, err := os.Stat(file)
	if err != nil {
		return "", err
	}
	if st.IsDir() {
		return "", fmt.Errorf("ディレクトリは表示できません: %s", file)
	}
	return file, nil
}
