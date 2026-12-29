package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
)

var slackTimestamp = regexp.MustCompile(`^[0-9]{10}\.[0-9]{6}$`)
var ansiEscape = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)

// Grouped messages may omit the sender. The receiving turn verifies every candidate in Slack.
const query = `() => {
	const bottom = document.getElementById("message-list_bottomSpacer");
	const list = bottom?.parentElement;
	return {
		path: location.origin + location.pathname,
		bottom: !!list,
		messages: [...(list?.querySelectorAll("[data-qa=message_container]") ?? [])]
			.filter(row => row.dataset.qaPlaceholder === "false")
			.map(row => ({
				channel: row.dataset.msgChannelId,
				ts: row.dataset.msgTs,
				sender: row.querySelector("[data-qa=message_sender_name]")?.dataset.messageSender ?? "",
				app: !!row.querySelector("[data-qa=message_sender_app_badge]")
			}))
	};
}`

type snapshot struct {
	Path     string
	Bottom   bool
	Messages []slackMessage
}

type slackMessage struct {
	Channel string
	TS      string
	Sender  string
	App     bool
}

type settings struct {
	playwright, herdr, session, team, channel, sender, pane, cursor, after string
	interval                                                               time.Duration
}

func main() {
	var c settings
	flag.StringVar(&c.playwright, "playwright", "playwright-cli", "Playwright CLI path")
	flag.StringVar(&c.herdr, "herdr", "herdr", "Herdr CLI path")
	flag.StringVar(&c.session, "session", "slack-bridge", "attached Playwright session")
	flag.StringVar(&c.team, "team", "", "Slack client workspace ID")
	flag.StringVar(&c.channel, "channel", "", "Slack channel ID")
	flag.StringVar(&c.sender, "sender", "", "verified Slack user ID")
	flag.StringVar(&c.pane, "pane", "", "resolved Codex pane ID")
	flag.StringVar(&c.cursor, "cursor", "", "local cursor file")
	flag.StringVar(&c.after, "after", "", "verified Slack timestamp for a new cursor")
	flag.DurationVar(&c.interval, "interval", 30*time.Second, "polling interval")
	flag.Parse()

	id := regexp.MustCompile(`^[A-Z][A-Z0-9]+$`)
	pane := regexp.MustCompile(`^w[[:alnum:]]+:p[[:alnum:]]+$`)
	if !id.MatchString(c.team) || !id.MatchString(c.channel) || !id.MatchString(c.sender) ||
		!pane.MatchString(c.pane) || c.cursor == "" || c.interval < time.Second {
		flag.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := c.watch(ctx); err != nil {
		log.Fatal(err)
	}
}

func (c settings) watch(ctx context.Context) error {
	lock, err := os.OpenFile(c.cursor+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return errors.New("a watcher already owns this cursor")
	}
	cutoff, err := c.loadCursor()
	if err != nil {
		return err
	}

	log.Print("watching the configured Slack tab")
	var previousError string
	for ctx.Err() == nil {
		next, err := c.poll(ctx, cutoff)
		if err != nil {
			if err.Error() != previousError {
				log.Printf("waiting: %v", err)
				previousError = err.Error()
			}
		} else {
			if previousError != "" {
				log.Print("watching resumed")
				previousError = ""
			}
			if next != cutoff {
				if err := c.saveCursor(next); err != nil {
					return err
				}
				cutoff = next
			}
		}
		select {
		case <-ctx.Done():
		case <-time.After(c.interval):
		}
	}
	return nil
}

type cursorState struct {
	Team, Channel, Sender, Pane, Timestamp string
}

func (c settings) loadCursor() (string, error) {
	data, err := os.ReadFile(c.cursor)
	if errors.Is(err, os.ErrNotExist) && slackTimestamp.MatchString(c.after) {
		return c.after, c.saveCursor(c.after)
	}
	if err != nil {
		return "", err
	}
	var state cursorState
	if json.Unmarshal(data, &state) != nil || state.Team != c.team || state.Channel != c.channel ||
		state.Sender != c.sender || state.Pane != c.pane || !slackTimestamp.MatchString(state.Timestamp) {
		return "", errors.New("cursor does not match the configured Slack channel and Codex pane")
	}
	return state.Timestamp, nil
}

func (c settings) saveCursor(ts string) error {
	data, err := json.Marshal(cursorState{c.team, c.channel, c.sender, c.pane, ts})
	if err != nil {
		return err
	}
	temp := c.cursor + ".next"
	if err := os.WriteFile(temp, data, 0600); err != nil {
		return err
	}
	return os.Rename(temp, c.cursor)
}

func (c settings) poll(ctx context.Context, cutoff string) (string, error) {
	raw, err := run(ctx, c.playwright, "-s="+c.session, "--raw", "eval", query)
	if err != nil {
		return cutoff, errors.New("cannot read the Playwright session")
	}
	var view snapshot
	if json.Unmarshal(raw, &view) != nil || view.Path != "https://app.slack.com/client/"+c.team+"/"+c.channel ||
		!view.Bottom || len(view.Messages) == 0 {
		return cutoff, errors.New("open the configured Slack channel at its latest messages")
	}
	slices.SortFunc(view.Messages, func(a, b slackMessage) int {
		return strings.Compare(a.TS, b.TS)
	})
	latest, notify := cutoff, view.Messages[0].TS > cutoff
	for _, message := range view.Messages {
		if message.Channel != c.channel || !slackTimestamp.MatchString(message.TS) {
			return cutoff, errors.New("Slack returned an unrecognized message row")
		}
		if message.TS <= cutoff {
			continue
		}
		latest = message.TS
		if !message.App && (message.Sender == c.sender || message.Sender == "") {
			notify = true
		}
	}
	if latest == cutoff || !notify {
		return latest, nil
	}
	if err := c.deliver(ctx, cutoff, latest); err != nil {
		return cutoff, err
	}
	log.Print("submitted a Slack notification to the Codex pane")
	return latest, nil
}

type herdrAgent struct {
	Pane   string `json:"pane_id"`
	Kind   string `json:"agent"`
	Status string `json:"agent_status"`
}

func (c settings) deliver(ctx context.Context, after, through string) error {
	output, err := run(ctx, c.herdr, "agent", "list")
	if err != nil {
		return errors.New("cannot check Herdr")
	}
	var agents struct {
		Result struct {
			Agents []herdrAgent
		}
	}
	if json.Unmarshal(output, &agents) != nil {
		return errors.New("cannot read the Herdr agent list")
	}
	ready := slices.ContainsFunc(agents.Result.Agents, func(a herdrAgent) bool {
		return a.Pane == c.pane && a.Kind == "codex" && (a.Status == "idle" || a.Status == "done")
	})
	if !ready {
		return errors.New("waiting for the configured Codex pane to be idle")
	}
	output, err = run(ctx, c.herdr, "pane", "read", c.pane, "--source", "visible", "--raw")
	if err != nil || !emptyPrompt(ansiEscape.ReplaceAllString(string(output), "")) {
		return errors.New("waiting for an empty Codex input field")
	}
	prompt := fmt.Sprintf("[slack-session-bridge] Chrome で新着候補を検知しました。チャンネル %s、本人の Slack ID %s、対象範囲は (%s, %s] です。\n"+
		"最新版の ~/.config/claude/skills/slack-session-bridge/SKILL.md を開き、「Playwrightからの通知」に従ってください。処理後はターンを終了してください。", c.channel, c.sender, after, through)
	if _, err := run(ctx, c.herdr, "agent", "prompt", c.pane, prompt); err != nil {
		return errors.New("Herdr did not accept the Slack notification")
	}
	return nil
}

func emptyPrompt(screen string) bool {
	lines := strings.Split(screen, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "›") {
			return line == "› Ask Codex to do anything" && i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == ""
		}
	}
	return false
}

func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Output()
}
