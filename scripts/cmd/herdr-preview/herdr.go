package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const layerID = "preview"

type graphicsInfo struct {
	CellW     int    `json:"cell_width_px"`
	CellH     int    `json:"cell_height_px"`
	Transport string `json:"file_frame_transport"`
}

func socketPath() string {
	if p := os.Getenv("HERDR_SOCKET_PATH"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config/herdr/herdr.sock")
}

func rpc(method string, params, result any) error {
	conn, err := net.DialTimeout("unix", socketPath(), 3*time.Second)
	if err != nil {
		return fmt.Errorf("herdr socket: %w", err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	if err := json.NewEncoder(conn).Encode(map[string]any{"id": "herdr-preview", "method": method, "params": params}); err != nil {
		return err
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	var resp struct {
		Result json.RawMessage `json:"result"`
		Error  json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(line, &resp); err != nil {
		return err
	}
	if len(resp.Error) > 0 {
		return fmt.Errorf("%s: %s", method, resp.Error)
	}
	if result == nil {
		return nil
	}
	return json.Unmarshal(resp.Result, result)
}

func paneGraphicsInfo(pane string) (graphicsInfo, error) {
	var info graphicsInfo
	if err := rpc("pane.graphics.info", map[string]any{"pane_id": pane}, &info); err != nil {
		return info, err
	}
	if info.Transport != "direct-kitty" {
		return info, fmt.Errorf("この端末は画像表示に対応していません (file_frame_transport=%q)。Ghostty で接続した Herdr が必要です", info.Transport)
	}
	if info.CellW <= 0 || info.CellH <= 0 {
		return info, errors.New("セルの寸法を取得できません")
	}
	return info, nil
}

func herdrCLI(args ...string) ([]byte, error) {
	bin := os.Getenv("HERDR_BIN_PATH")
	if bin == "" {
		bin = "herdr"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("herdr %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
