//go:build ignore

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type libEntry struct {
	name   string
	url    string
	sha256 string
}

func parseWindowsX64(yamlText string) []libEntry {
	lines := strings.Split(yamlText, "\n")
	inWin := false
	var entries []libEntry
	var cur libEntry
	flush := func() {
		if cur.name != "" && cur.url != "" {
			entries = append(entries, cur)
		}
		cur = libEntry{}
	}
	for _, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "    ") && strings.HasSuffix(trimmed, ":") {
			flush()
			inWin = trimmed == "windows_x64:"
			continue
		}
		if !inWin {
			continue
		}
		if strings.HasPrefix(trimmed, "- name:") {
			flush()
			cur.name = strings.TrimSpace(strings.TrimPrefix(trimmed, "- name:"))
		} else if strings.HasPrefix(trimmed, "url:") {
			cur.url = strings.TrimSpace(strings.TrimPrefix(trimmed, "url:"))
		} else if strings.HasPrefix(trimmed, "sha256:") {
			cur.sha256 = strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "sha256:")), `"`)
		}
	}
	flush()
	return entries
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "usage: fetch_ffmpeg_windows.go <nsgo-natives.yaml> <dest-dir>\n")
		os.Exit(1)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "read yaml: %v\n", err)
		os.Exit(1)
	}
	destDir := os.Args[2]
	entries := parseWindowsX64(string(data))
	if len(entries) == 0 {
		fmt.Fprintf(os.Stderr, "no windows_x64 libraries found\n")
		os.Exit(1)
	}
	for _, e := range entries {
		dst := filepath.Join(destDir, e.name)
		if existing, err := os.ReadFile(dst); err == nil {
			sum := sha256.Sum256(existing)
			if hex.EncodeToString(sum[:]) == e.sha256 {
				fmt.Printf("OK (cached): %s\n", e.name)
				continue
			}
		}
		fmt.Printf("Downloading %s...\n", e.name)
		resp, err := http.Get(e.url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "download %s: %v\n", e.name, err)
			os.Exit(1)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 {
			fmt.Fprintf(os.Stderr, "download %s status=%d err=%v\n", e.name, resp.StatusCode, err)
			os.Exit(1)
		}
		sum := sha256.Sum256(body)
		got := hex.EncodeToString(sum[:])
		if e.sha256 != "" && got != e.sha256 {
			fmt.Fprintf(os.Stderr, "sha256 mismatch for %s: got %s want %s\n", e.name, got, e.sha256)
			os.Exit(1)
		}
		if err := os.WriteFile(dst, body, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", dst, err)
			os.Exit(1)
		}
		fmt.Printf("Verified: %s (%d bytes)\n", e.name, len(body))
	}
}
