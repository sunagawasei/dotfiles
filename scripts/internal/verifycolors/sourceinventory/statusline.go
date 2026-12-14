package sourceinventory

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/sunagawasei/dotfiles/scripts/internal/verifycolors"
)

var (
	statuslineColorPattern = regexp.MustCompile(`^\s*(C_[A-Z]+)=.*\{\{rgb:([a-z_]+\.[a-z_]+)\}\}`)
	statuslineUsePattern   = regexp.MustCompile(`\$\{(C_[A-Z]+)\}`)
)

func extractStatusline(root string, result *Result) error {
	const relative = "scripts/cmd/generate-colors/main.go"
	path := sourcePath(root, relative)
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	colors := make(map[string][]verifycolors.TokenRef)
	uses := make(map[string]string)
	inStatusline := false
	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		source := fmt.Sprintf("%s:%d", relative, lineNumber)
		if match := statuslineColorPattern.FindStringSubmatch(line); match != nil {
			colors[match[1]] = append(colors[match[1]], verifycolors.TokenRef(match[2]))
		}
		switch {
		case strings.HasSuffix(line, "# BEGIN GENERATED COLORS: SEGMENTS"):
			inStatusline = true
		case line == "# END GENERATED COLORS: SEGMENTS":
			inStatusline = false
		case inStatusline:
			for _, match := range statuslineUsePattern.FindAllStringSubmatch(line, -1) {
				if _, seen := uses[match[1]]; !seen {
					uses[match[1]] = source
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	for colorVar, source := range uses {
		tokens := colors[colorVar]
		if len(tokens) == 0 {
			return fmt.Errorf("%s: no foreground token found for %s", source, colorVar)
		}
		stateNames := statuslineStateNames(len(tokens))
		for i, token := range tokens {
			consumerID := "statusline." + statuslineColorID(colorVar)
			if stateNames[i] != "" {
				consumerID += "." + stateNames[i]
			}
			result.addPair(defaultTextPair(
				consumerID,
				token,
				verifycolors.AmbientBackground(),
				[]verifycolors.RenderProfile{verifycolors.ProfileTruecolor},
				source,
			))
		}
	}
	return nil
}

func statuslineColorID(colorVar string) string {
	switch colorVar {
	case "C_PCT":
		return "context"
	case "C_BUSY":
		return "busy.background"
	default:
		return strings.ToLower(strings.TrimPrefix(colorVar, "C_"))
	}
}

func statuslineStateNames(count int) []string {
	if count == 3 {
		return []string{"critical", "warning", "safe"}
	}
	names := make([]string, count)
	return names
}
