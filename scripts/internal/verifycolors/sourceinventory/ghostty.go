package sourceinventory

import (
	"fmt"
	"os"
	"strings"

	"github.com/sunagawasei/dotfiles/scripts/internal/verifycolors"
)

func extractGhosttyTheme(root string, result *Result) error {
	const relative = "scripts/cmd/generate-colors/main.go"
	content, err := os.ReadFile(sourcePath(root, relative))
	if err != nil {
		return err
	}

	type field struct {
		token verifycolors.TokenRef
		line  int
	}
	fields := map[string]field{}
	inTemplate := false
	for index, line := range strings.Split(string(content), "\n") {
		if !inTemplate {
			inTemplate = strings.HasPrefix(line, "const ghosttyThemeTemplate = `")
			continue
		}
		if line == "`" {
			break
		}
		key, value, ok := strings.Cut(line, " = ")
		if !ok || key == "palette" {
			continue
		}
		if token, ok := placeholderAfter(value, ""); ok {
			fields[key] = field{token: token, line: index + 1}
		}
	}

	for _, pair := range []struct{ id, foreground, background string }{
		{"foreground", "foreground", "background"},
		{"cursor", "cursor-text", "cursor-color"},
		{"selection", "selection-foreground", "selection-background"},
		{"search", "search-foreground", "search-background"},
		{"search_selected", "search-selected-foreground", "search-selected-background"},
	} {
		foreground, background := fields[pair.foreground], fields[pair.background]
		if foreground.line == 0 || background.line == 0 {
			return fmt.Errorf("missing Ghostty color placeholders for %s and %s", pair.foreground, pair.background)
		}
		spec := defaultTextPair("ghostty."+pair.id, foreground.token,
			verifycolors.TokenBackground(background.token), []verifycolors.RenderProfile{verifycolors.ProfileTruecolor},
			fmt.Sprintf("%s:%d", relative, foreground.line))
		if pair.id == "foreground" {
			spec.Class = verifycolors.ClassReportOnly
			spec.Reason = "透過背景の合成色は背後のウィンドウによって変わる"
		}
		result.addPair(spec)
	}
	return nil
}
