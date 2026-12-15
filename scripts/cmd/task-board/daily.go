package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

func isDailyBoard(path string) bool {
	root := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	return inTasksDir(filepath.Dir(path)) && filepath.Base(root) == "work-management"
}

type dailySpace struct {
	ID      string `json:"workspace_id"`
	Label   string
	Focused bool
	Tokens  map[string]string
}

func (h herdr) spaces() ([]dailySpace, error) {
	var result struct{ Workspaces []dailySpace }
	err := h.request(&result, "workspace", "list")
	return result.Workspaces, err
}

type sessionInfo struct {
	Project string
	Tag     string  `json:"tag_id"`
	Start   string  `json:"start_time"`
	Seconds float64 `json:"current_session_seconds"`
}
type clockInfo struct {
	Status    *sessionInfo
	Summaries []struct {
		Project string
		Tag     string  `json:"tag_id"`
		Seconds float64 `json:"total_seconds"`
	}
}

func clockCommand(out any, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// ログインシェルで PATH が初期化された場合も、インストール先だけを参照する。
	bin, err := exec.LookPath("worklog")
	if errors.Is(err, exec.ErrNotFound) {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return homeErr
		}
		bin, err = exec.LookPath(filepath.Join(home, ".local", "bin", "worklog"))
	}
	if err != nil {
		return err
	}
	data, err := exec.CommandContext(ctx, bin, append(args, "--json")...).Output()
	if err != nil {
		return fmt.Errorf("worklog %s: %w", args[0], err)
	}
	return json.Unmarshal(data, out)
}

func readClock() (clockInfo, error) {
	var c clockInfo
	if err := clockCommand(&c, "status"); err != nil {
		return c, err
	}
	if c.Summaries == nil || (c.Status != nil && (c.Status.Start == "" || c.Status.Project == "")) {
		return c, errors.New("worklog status の形式を確認してください")
	}
	return c, nil
}

func durationText(seconds float64) string {
	m := int(seconds) / 60
	return fmt.Sprintf("%d:%02d", m/60, m%60)
}

func linkedSpace(spaces []dailySpace, root, project string) string {
	var match string
	for _, w := range spaces {
		if (w.ID == root || w.Tokens["parentws"] == root) && w.Label == project {
			if match != "" {
				return ""
			}
			match = w.ID
		}
	}
	return match
}

// 概要ペインが突然閉じた場合も、計測表示を残さないよう有効期限を付ける。
func (h herdr) watchDaily(b binding, summaries <-chan string) {
	for counts := range summaries {
		if !h.exists(b.Owner) || !h.exists(b.Strip) {
			continue
		}
		spaces, err := h.spaces()
		if err != nil {
			continue
		}
		root := b.Owner.Workspace
		if root == "" {
			continue
		}
		var other bool
		for _, w := range spaces {
			if w.ID != root && w.Tokens["daily"] != "" {
				other = true
			}
		}
		if other {
			continue
		}
		name, elapsed, total, ws := "取得不可", "—", "—", ""
		if c, err := readClock(); err == nil {
			var sum float64
			for _, s := range c.Summaries {
				sum += s.Seconds
			}
			total = durationText(sum)
			name = "停止中"
			if active := c.Status; active != nil {
				name = "▶ " + terminalText(active.Project, 24)
				elapsed = durationText(active.Seconds)
				ws = linkedSpace(spaces, root, active.Project)
			}
		}
		args := []string{"workspace", "report-metadata", root, "--source", "daily-board", "--ttl-ms", "45000",
			"--token", "daily=" + time.Now().Format("01/02"), "--token", "dailyowner=" + b.Owner.ID,
			"--token", "daytasks=" + counts, "--token", "project=" + name,
			"--token", "elapsed=" + elapsed, "--token", "today=" + total}
		if ws != "" {
			args = append(args, "--token", "timedws="+ws)
		} else {
			args = append(args, "--clear-token", "timedws")
		}
		if _, err := h.command(args...); err != nil {
			fmt.Fprintln(os.Stderr, "DAILY: workspace metadata unavailable")
		}
	}
}

func clockPopup() error {
	reader := bufio.NewReader(os.Stdin)
	ask := func(prompt string) string {
		fmt.Print(prompt)
		s, err := reader.ReadString('\n')
		if err != nil {
			return ""
		}
		return strings.TrimSpace(s)
	}
	h, err := newHerdr()
	if err != nil {
		return err
	}
	if err := h.pickClock(ask); err != nil {
		fmt.Println(err)
	}
	ask("\nEnter で閉じる ")
	return nil
}

func (h herdr) dailyActive(spaces []dailySpace, root string) bool {
	for _, w := range spaces {
		if w.ID == root && w.Focused && w.Tokens["daily"] != "" && w.Tokens["dailyowner"] != "" {
			b, err := readBinding(h.bindingPath(w.Tokens["dailyowner"]))
			return err == nil && b.Owner.Workspace == root && isDailyBoard(b.Path) && h.exists(b.Owner) && h.exists(b.Strip)
		}
	}
	return false
}

func (h herdr) pickClock(ask func(string) string) error {
	root := os.Getenv("HERDR_ACTIVE_WORKSPACE_ID")
	spaces, err := h.spaces()
	if err != nil {
		return err
	}
	if !h.dailyActive(spaces, root) {
		return errors.New("DAILY のタスク一覧を開いた管理元で prefix + Shift + L を押してください。")
	}
	before, err := readClock()
	if err != nil {
		return err
	}
	fmt.Println("✣ WORKLOG   /   DAILY")
	old := "停止中"
	if before.Status != nil {
		old = before.Status.Project
	}
	fmt.Println("現在  " + terminalText(old, 80))
	var names []string
	for _, s := range before.Summaries {
		names = append(names, s.Project)
		fmt.Printf(" %2d  %s   %s\n", len(names), terminalText(s.Project, 64), durationText(s.Seconds))
	}
	for _, w := range spaces {
		if w.Tokens["parentws"] == root && w.Label != "" && !slices.Contains(names, w.Label) {
			names = append(names, w.Label)
			fmt.Printf(" %2d  %s  · handoff\n", len(names), terminalText(w.Label, 64))
		}
	}
	choice := ask("番号 / n 新規 / s 停止 / 空欄で取消 › ")
	if choice == "" {
		return nil
	}
	action, project, tag := "switch", "", ""
	if choice == "s" {
		if before.Status == nil {
			return errors.New("計測は停止中です。")
		}
		action = "stop"
	} else {
		if before.Status == nil {
			action = "new"
		}
		if choice == "n" {
			project = ask("作業名 › ")
		} else {
			i, err := strconv.Atoi(choice)
			if err != nil || i < 1 || i > len(names) {
				return errors.New("一覧にない番号です。")
			}
			project = names[i-1]
		}
		if project == "" {
			return nil
		}
		if strings.HasPrefix(project, "-") || strings.ContainsAny(project, "\r\n\x1b") {
			return errors.New("作業名を確認してください。")
		}
		var tags []struct {
			ID   int
			Name string
		}
		if err := clockCommand(&tags, "tag", "list"); err != nil {
			return err
		}
		for _, s := range before.Summaries {
			if s.Project == project {
				tag = s.Tag
			}
		}
		for _, t := range tags {
			fmt.Printf(" %d  %s\n", t.ID, terminalText(t.Name, 60))
		}
		if tag == "" {
			tag = ask("タグID › ")
		}
		if tag == "" {
			return nil
		}
		found := false
		for _, t := range tags {
			if strconv.Itoa(t.ID) == tag {
				found = true
				fmt.Printf("タグ %s  %s\n", tag, terminalText(t.Name, 60))
			}
		}
		if !found {
			return errors.New("タグIDを確認してください。")
		}
		if before.Status != nil && before.Status.Project == project && before.Status.Tag == tag {
			return errors.New("すでに計測中です。")
		}
	}
	next := project
	if action == "stop" {
		next = "停止"
	}
	fmt.Printf("%s  %s → %s\n", action, terminalText(old, 160), terminalText(next, 160))
	if ask("実行するには yes › ") != "yes" {
		return nil
	}
	spaces, err = h.spaces()
	if err != nil || !h.dailyActive(spaces, root) {
		return errors.New("管理元が変わったので取り消しました。")
	}
	current, err := readClock()
	if err != nil {
		return err
	}
	if (before.Status == nil) != (current.Status == nil) || before.Status != nil && (before.Status.Start != current.Status.Start || before.Status.Project != current.Status.Project || before.Status.Tag != current.Status.Tag) {
		return errors.New("計測状態が変わったので取り消しました。")
	}
	args := []string{action}
	if action != "stop" {
		args = append(args, project, tag)
	}
	var result json.RawMessage
	if err := clockCommand(&result, args...); err != nil {
		return fmt.Errorf("実行結果を確認できません。再実行前に status を確認してください: %w", err)
	}
	after, err := readClock()
	if err != nil {
		return err
	}
	if action == "stop" && after.Status != nil || action != "stop" && (after.Status == nil || after.Status.Project != project || after.Status.Tag != tag) {
		return errors.New("実行後の計測状態が一致しません。")
	}
	fmt.Println("✓ 計測状態を確認しました。表示は約15秒以内に更新されます。")
	return nil
}
