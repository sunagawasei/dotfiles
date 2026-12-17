// Package herdrstack interprets herdr.nix's patch list and checks that a
// stack branch (one commit per patch, commit subject = patch file name)
// matches it. Shelling out to git stays in cmd/herdr-stack.
package herdrstack

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	patchesBlock = regexp.MustCompile(`(?s)\bpatches\s*=\s*\[(.*?)\]\s*;`)
	patchEntry   = regexp.MustCompile(`(?m)^\s*\./patches/([A-Za-z0-9._-]+\.patch)\s*$`)
)

// ParsePatchList returns the patch file names listed in the first
// `patches = [ ... ];` block of herdr.nix, in application order. Comment
// lines inside the block are ignored.
func ParsePatchList(nix []byte) ([]string, error) {
	block := patchesBlock.FindSubmatch(nix)
	if block == nil {
		return nil, errors.New("herdr.nix has no `patches = [ ... ];` block")
	}
	var names []string
	seen := map[string]bool{}
	for _, m := range patchEntry.FindAllSubmatch(block[1], -1) {
		name := string(m[1])
		if seen[name] {
			return nil, fmt.Errorf("herdr.nix lists %s more than once", name)
		}
		seen[name] = true
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, errors.New("herdr.nix patches block has no entries")
	}
	return names, nil
}

// CheckStack verifies the stack's commit subjects equal the herdr.nix patch
// list, in the same order. The error names the first divergence so the next
// operation (register in herdr.nix / reorder commits) is obvious.
func CheckStack(subjects, listed []string) error {
	for i := range max(len(subjects), len(listed)) {
		switch {
		case i >= len(listed):
			return fmt.Errorf("stack commit %d (%s) is not registered in herdr.nix", i+1, subjects[i])
		case i >= len(subjects):
			return fmt.Errorf("herdr.nix entry %d (%s) has no stack commit", i+1, listed[i])
		case subjects[i] != listed[i]:
			return fmt.Errorf("position %d: stack has %s but herdr.nix has %s", i+1, subjects[i], listed[i])
		}
	}
	return nil
}

// ValidateSubject rejects commit subjects that cannot be written back as a
// patch file name inside the patches directory.
func ValidateSubject(subject string) error {
	if !strings.HasSuffix(subject, ".patch") || strings.ContainsAny(subject, "/\\ ") || strings.HasPrefix(subject, ".") {
		return fmt.Errorf("commit subject %q is not a patch file name", subject)
	}
	return nil
}
