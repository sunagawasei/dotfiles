package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"
)

const monthlyRefreshInterval = 2 * time.Minute

type monthlyLimit struct {
	Remaining *int  `json:"remainingPercent"`
	ResetsAt  int64 `json:"resetsAt"`
}

type monthlyLimitCache struct {
	next    time.Time
	latest  monthlyLimit
	pending <-chan monthlyLimit
}

func (c *monthlyLimitCache) label(home string, now time.Time) string {
	if home == "" {
		return ""
	}
	select {
	case c.latest = <-c.pending:
		c.pending = nil
	default:
	}
	if c.pending == nil && !now.Before(c.next) {
		c.next = now.Add(monthlyRefreshInterval)
		result := make(chan monthlyLimit, 1)
		c.pending = result
		go func() { result <- readMonthlyLimit(home) }()
	}
	limit := c.latest
	if limit.Remaining == nil || *limit.Remaining < 0 || *limit.Remaining > 100 || limit.ResetsAt <= now.Unix() {
		return ""
	}
	return fmt.Sprintf("Month %d%% left", *limit.Remaining)
}

func readMonthlyLimit(home string) monthlyLimit {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "codex", "app-server", "--listen", "stdio://")
	cmd.Dir = home
	cmd.Env = append(os.Environ(), "CODEX_HOME="+home)
	input, err := cmd.StdinPipe()
	if err != nil {
		return monthlyLimit{}
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		_ = input.Close()
		return monthlyLimit{}
	}
	if err := cmd.Start(); err != nil {
		_ = input.Close()
		_ = output.Close()
		return monthlyLimit{}
	}
	receivedReply := false
	defer func() {
		_ = input.Close()
		if err := cmd.Wait(); err != nil && !receivedReply {
			_, _ = fmt.Fprintln(os.Stderr, "agmsg-statusline: waiting for Codex monthly limit process:", err)
		}
	}()
	// Keep stdin open until the server replies. Closing it shuts down the transport.
	const request = `{"id":0,"method":"initialize","params":{"clientInfo":{"name":"agmsg-statusline","version":"1.0.0"}}}
{"method":"initialized"}
{"id":1,"method":"account/rateLimits/read"}
`
	if _, err := fmt.Fprint(input, request); err != nil {
		return monthlyLimit{}
	}
	scanner := bufio.NewScanner(output)
	scanner.Buffer(make([]byte, 4096), maxStatusBytes)
	for scanner.Scan() {
		var reply struct {
			ID     *int `json:"id"`
			Result struct {
				RateLimits struct {
					Individual monthlyLimit `json:"individualLimit"`
				} `json:"rateLimits"`
			} `json:"result"`
		}
		if json.Unmarshal(scanner.Bytes(), &reply) == nil && reply.ID != nil && *reply.ID == 1 {
			receivedReply = true
			return reply.Result.RateLimits.Individual
		}
	}
	if err := scanner.Err(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "agmsg-statusline: reading Codex monthly limit response:", err)
	}
	return monthlyLimit{}
}
