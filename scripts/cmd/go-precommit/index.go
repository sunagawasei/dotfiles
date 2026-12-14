package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func readIndex() (map[string]string, error) {
	out, err := git("ls-files", "--stage", "--full-name", "-z")
	if err != nil {
		return nil, err
	}
	index := make(map[string]string)
	for entry := range strings.SplitSeq(string(out), "\x00") {
		if entry == "" {
			continue
		}
		header, path, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(header)
		if !ok || len(fields) != 3 || !filepath.IsLocal(path) {
			return nil, fmt.Errorf("invalid Git index entry")
		}
		mode, oid, stage := fields[0], fields[1], fields[2]
		if stage == "0" && (mode == "100644" || mode == "100755") && !excludedPath(path) {
			index[path] = oid
		}
	}
	return index, nil
}

func excludedPath(path string) bool {
	for component := range strings.SplitSeq(strings.ToLower(path), "/") {
		if component == ".env" || (strings.HasPrefix(component, ".env.") && component != ".env.example") {
			return true
		}
		if strings.Contains(component, "secrets") || strings.Contains(component, "token") ||
			strings.Contains(component, "credential") || strings.Contains(component, "private") {
			return true
		}
		switch component {
		case "id_rsa", "id_dsa", "id_ecdsa", "id_ed25519", "id_ecdsa_sk", "id_ed25519_sk":
			return true
		}
	}
	return false
}

// Read raw blobs to avoid applying checkout filters or following tracked symlinks.
func writeSnapshot(root string, index map[string]string) error {
	paths := sortedKeys(index)
	var requests strings.Builder
	for _, path := range paths {
		requests.WriteString(index[path])
		requests.WriteByte('\n')
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "cat-file", "--batch")
	cmd.Stdin, cmd.Stderr = strings.NewReader(requests.String()), os.Stderr
	stream, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	blobs := bufio.NewReader(stream)
	for _, path := range paths {
		if err := writeBlob(filepath.Join(root, path), index[path], blobs); err != nil {
			cancel()
			_ = cmd.Wait()
			return fmt.Errorf("snapshot %q: %w", path, err)
		}
	}
	return cmd.Wait()
}

func writeBlob(path, oid string, blobs *bufio.Reader) error {
	header, err := blobs.ReadString('\n')
	if err != nil {
		return err
	}
	fields := strings.Fields(header)
	if len(fields) != 3 || fields[0] != oid || fields[1] != "blob" {
		return fmt.Errorf("git could not read blob %s", oid)
	}
	size, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil || size < 0 {
		return fmt.Errorf("invalid Git blob size %q", fields[2])
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, copyErr := io.CopyN(file, blobs, size)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if delimiter, err := blobs.ReadByte(); err != nil || delimiter != '\n' {
		return fmt.Errorf("invalid Git blob delimiter")
	}
	return nil
}
