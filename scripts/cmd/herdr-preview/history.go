package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// replacePrevious は caller が前に開いたプレビューを閉じ、current を記録する。
// keep のときは閉じずに記録だけ足し、次回の通常の open でまとめて閉じる。
// pane ID は移動で変わるので、caller も対象も terminal_id で識別する。
func replacePrevious(caller, current string, keep bool) (err error) {
	f, err := openHistory(caller)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	b, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	var previous []string
	if len(b) > 0 {
		if err := json.Unmarshal(b, &previous); err != nil {
			previous = nil
		}
	}

	remaining, closeErr := previous, error(nil)
	if !keep && len(previous) > 0 {
		remaining, closeErr = closePanes(previous)
	}
	b, err = json.Marshal(append(remaining, current))
	if err != nil {
		return err
	}
	if err := f.Truncate(0); err != nil {
		return err
	}
	if _, err := f.WriteAt(b, 0); err != nil {
		return err
	}
	return closeErr
}

// openHistory は caller の記録ファイルを排他ロックして開く。ロックは Close で外れる。
func openHistory(caller string) (*os.File, error) {
	if caller == "" || filepath.Base(caller) != caller {
		return nil, fmt.Errorf("呼び出し元の terminal_id が不正です: %q", caller)
	}
	state := os.Getenv("XDG_STATE_HOME")
	if state == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		state = filepath.Join(home, ".local/state")
	}
	dir := filepath.Join(state, "herdr-preview")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, caller+".json"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return f, nil
}

// closePanes は残っている pane を閉じ、閉じられなかった terminal_id を返す。
// tab ではなく pane を閉じるので、利用者が同じ tab に足した pane は残る。
func closePanes(terminals []string) ([]string, error) {
	out, err := herdrCLI("pane", "list")
	if err != nil {
		return terminals, err
	}
	var list struct {
		Result struct {
			Panes []paneInfo `json:"panes"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return terminals, fmt.Errorf("pane の一覧を読めません: %w", err)
	}
	panes := make(map[string]string, len(list.Result.Panes))
	for _, p := range list.Result.Panes {
		panes[p.Terminal] = p.Pane
	}
	var remaining []string
	var errs []error
	for _, terminal := range terminals {
		pane, ok := panes[terminal]
		if !ok {
			continue
		}
		if _, err := herdrCLI("pane", "close", pane); err != nil {
			remaining = append(remaining, terminal)
			errs = append(errs, err)
		}
	}
	return remaining, errors.Join(errs...)
}
