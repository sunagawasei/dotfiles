package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var (
	channelIDPattern       = regexp.MustCompile(`^[CG][A-Z0-9]+$`)
	incomingWebhookPattern = regexp.MustCompile(`^https://hooks\.slack\.com/services/[A-Z0-9]+/[A-Z0-9]+/[A-Za-z0-9_-]+$`)
	workflowWebhookPattern = regexp.MustCompile(`^https://hooks\.slack\.com/triggers/[A-Z0-9]+/[A-Za-z0-9_-]+/[A-Za-z0-9_-]+$`)
)

func main() {
	if err := run(os.Args[1:], os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, input io.Reader) error {
	if len(args) != 2 || (args[0] != "check" && args[0] != "post") || !channelIDPattern.MatchString(args[1]) {
		return errors.New("usage: webhook {check|post} CHANNEL_ID")
	}

	rawURL, err := exec.Command("/usr/bin/security", "find-generic-password", "-s", "slack-session-bridge", "-a", args[1], "-w").Output()
	if err != nil {
		var exitErr *exec.ExitError
		// security returns errSecItemNotFound (-25300) as the low 8 bits.
		if args[0] == "check" && errors.As(err, &exitErr) && exitErr.ExitCode() == 44 {
			fmt.Println("Webhook not configured")
			return nil
		}
		return errors.New("could not read the channel webhook from Keychain")
	}
	webhookURL := strings.TrimSpace(string(rawURL))
	if !incomingWebhookPattern.MatchString(webhookURL) && !workflowWebhookPattern.MatchString(webhookURL) {
		return errors.New("Keychain entry is not a supported Slack webhook URL")
	}
	if args[0] == "check" {
		fmt.Println("Webhook configured")
		return nil
	}

	const maxMessageBytes = 160000
	message, err := io.ReadAll(io.LimitReader(input, maxMessageBytes+1))
	if err != nil {
		return errors.New("could not read the message")
	}
	if len(message) > maxMessageBytes || strings.TrimSpace(string(message)) == "" {
		return errors.New("message is empty or too large")
	}

	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return post(client, webhookURL, string(message))
}

func post(client *http.Client, webhookURL, message string) error {
	body, err := json.Marshal(struct {
		Text string `json:"text"`
	}{Text: message})
	if err != nil {
		return errors.New("could not encode the message")
	}

	resp, err := client.Post(webhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return errors.New("could not confirm webhook delivery")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}
	const maxResponseBytes = 4096
	result, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(result) > maxResponseBytes {
		return errors.New("could not confirm webhook delivery")
	}
	if workflowWebhookPattern.MatchString(webhookURL) {
		var response struct {
			OK bool `json:"ok"`
		}
		if json.Unmarshal(result, &response) == nil && response.OK {
			return nil
		}
	} else if strings.TrimSpace(string(result)) == "ok" {
		return nil
	}
	return errors.New("could not confirm webhook delivery")
}
