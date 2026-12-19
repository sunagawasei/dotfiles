// Command rift-chrome-nudge makes Rift manage the window of a freshly launched
// Chrome. Rift only discovers the window when focus changes to it, but a new
// Chrome is already frontmost, so the nudge first refocuses another app.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	chromeBundleID = "com.google.Chrome"
	// pgrep -f matches the full command line. The trailing $ leaves out the
	// automation Chrome, whose command line carries extra flags.
	chromePattern = `Google Chrome\.app/Contents/MacOS/Google Chrome$`

	pollInterval = time.Second
	// A window needs about a second after launch before activation raises it.
	nudgeInterval = time.Second
	nudgeTimeout  = 15 * time.Second

	// fallbackBundleID takes focus when no other frontmost app was seen.
	fallbackBundleID = "com.apple.finder"
)

// newPids returns the pids in current that are not in seen.
func newPids(seen map[int]bool, current []int) []int {
	var fresh []int
	for _, pid := range current {
		if !seen[pid] {
			fresh = append(fresh, pid)
		}
	}
	slices.Sort(fresh)
	return fresh
}

// managed reports whether the `rift-cli query workspaces` output holds a
// window of pid.
func managed(workspacesJSON []byte, pid int) (bool, error) {
	var workspaces []struct {
		Windows []struct {
			ID struct {
				Pid int `json:"pid"`
			} `json:"id"`
		} `json:"windows"`
	}
	if err := json.Unmarshal(workspacesJSON, &workspaces); err != nil {
		return false, err
	}
	for _, ws := range workspaces {
		for _, w := range ws.Windows {
			if w.ID.Pid == pid {
				return true, nil
			}
		}
	}
	return false, nil
}

// frontmost returns the bundle ID of the frontmost app in the `rift-cli query
// applications` output, or "" when there is none.
func frontmost(applicationsJSON []byte) (string, error) {
	var apps []struct {
		BundleID    string `json:"bundle_id"`
		IsFrontmost bool   `json:"is_frontmost"`
	}
	if err := json.Unmarshal(applicationsJSON, &apps); err != nil {
		return "", err
	}
	for _, a := range apps {
		if a.IsFrontmost {
			return a.BundleID, nil
		}
	}
	return "", nil
}

func queryFrontmost(riftCLI string) (string, error) {
	out, err := exec.Command(riftCLI, "query", "applications").Output()
	if err != nil {
		return "", err
	}
	return frontmost(out)
}

func chromePids() ([]int, error) {
	out, err := exec.Command("pgrep", "-f", chromePattern).Output()
	if err != nil {
		// pgrep exits 1 when nothing matches
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return nil, nil
		}
		return nil, err
	}
	var pids []int
	for field := range strings.FieldsSeq(string(out)) {
		pid, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("pgrep output %q: %w", field, err)
		}
		pids = append(pids, pid)
	}
	return pids, nil
}

// nudge changes focus until Rift lists a window for pid or the timeout passes.
// While Chrome is frontmost it activates other instead, so the next activation
// of Chrome is a real focus change.
func nudge(riftCLI string, pid int, other string) {
	deadline := time.Now().Add(nudgeTimeout)
	for time.Now().Before(deadline) {
		out, err := exec.Command(riftCLI, "query", "workspaces").Output()
		if err != nil {
			log.Printf("rift-cli query workspaces: %v", err)
			return
		}
		ok, err := managed(out, pid)
		if err != nil {
			log.Printf("parse workspaces: %v", err)
			return
		}
		if ok {
			log.Printf("chrome pid %d is managed", pid)
			return
		}
		front, err := queryFrontmost(riftCLI)
		if err != nil {
			log.Printf("rift-cli query applications: %v", err)
			return
		}
		target := chromeBundleID
		if front == chromeBundleID {
			target = other
		}
		if err := exec.Command("open", "-b", target).Run(); err != nil {
			log.Printf("open -b %s: %v", target, err)
			return
		}
		time.Sleep(nudgeInterval)
	}
	log.Printf("chrome pid %d not managed within %s", pid, nudgeTimeout)
}

func main() {
	riftCLI := flag.String("rift-cli", "rift-cli", "path to rift-cli")
	flag.Parse()

	// Chrome already running at start is left alone.
	seen := map[int]bool{}
	if pids, err := chromePids(); err == nil {
		for _, pid := range pids {
			seen[pid] = true
		}
	}

	// The app that was frontmost before Chrome took focus.
	other := fallbackBundleID
	for range time.Tick(pollInterval) {
		if front, err := queryFrontmost(*riftCLI); err == nil && front != "" && front != chromeBundleID {
			other = front
		}
		pids, err := chromePids()
		if err != nil {
			log.Printf("pgrep: %v", err)
			continue
		}
		for _, pid := range newPids(seen, pids) {
			seen[pid] = true
			log.Printf("chrome launched: pid %d", pid)
			nudge(*riftCLI, pid, other)
		}
	}
}
