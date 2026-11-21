// Command agmsg-statusline renders AGMSG review activity for the two CLI footers.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	switch {
	case len(os.Args) == 3 && os.Args[1] == "claude":
		if sessionID.MatchString(os.Args[2]) {
			fmt.Println(readWorkflow("claude", os.Args[2], "").label(time.Now()))
		}
	case len(os.Args) == 3 && os.Args[1] == "diagnose-claude":
		if sessionID.MatchString(os.Args[2]) {
			status := readStatus()
			fmt.Println(status.label("claude", os.Args[2], "", time.Now()))
		}
	case len(os.Args) == 2 && os.Args[1] == "mcp":
		codexHome := os.Getenv("CODEX_HOME")
		if codexHome == "" {
			if home, err := os.UserHomeDir(); err == nil {
				codexHome = filepath.Join(home, ".codex")
			}
		}
		if err := serve(os.Stdin, os.Stdout, canonicalHome(codexHome)); err != nil {
			fmt.Fprintln(os.Stderr, "agmsg-statusline: MCP connection closed:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: agmsg-statusline claude SESSION_ID | diagnose-claude SESSION_ID | mcp")
		os.Exit(2)
	}
}
