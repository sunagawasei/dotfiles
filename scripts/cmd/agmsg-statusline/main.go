// Command agmsg-statusline renders AGMSG delivery observations for the two CLI footers.
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	switch {
	case len(os.Args) == 3 && os.Args[1] == "claude":
		if sessionID.MatchString(os.Args[2]) {
			status := readStatus()
			fmt.Println(status.label("claude", os.Args[2], "", time.Now()))
		}
	case len(os.Args) == 2 && os.Args[1] == "mcp":
		if err := serve(os.Stdin, os.Stdout, canonicalHome(os.Getenv("CODEX_HOME"))); err != nil {
			fmt.Fprintln(os.Stderr, "agmsg-statusline: MCP connection closed:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: agmsg-statusline claude SESSION_ID | mcp")
		os.Exit(2)
	}
}
