package main

import (
	"fmt"
	"os"
	"strings"
)

// handleJSONSnippetFallback reads a pasted MCP snippet after the form releases
// the terminal. OpenCode retains its URL and uses environment references for secrets.
func handleJSONSnippetFallback(raw string) string {
	if !strings.HasPrefix(strings.TrimSpace(raw), "{") {
		return raw
	}

	input := openInteractiveInput()
	if input == nil {
		fmt.Fprintln(os.Stderr, "Error: JSON snippet detected but no interactive input available to read remaining lines.")
		os.Exit(1)
	}
	defer input.Close()

	return parseSnippetPaste(strings.TrimSpace(raw), newScanner(input))
}

// isAccessibleMode returns true when the TUI should fall back to the accessible
// (plain-prompt) rendering mode. Triggers:
//   - ACCESSIBLE env var is set (explicit opt-in)
//   - Windows legacy cmd.exe without ConPTY (no WT_SESSION, no TERM_PROGRAM, no TERM)
func isAccessibleMode() bool {
	if os.Getenv("ACCESSIBLE") != "" {
		return true
	}
	if isWindowsRuntime() &&
		os.Getenv("WT_SESSION") == "" &&
		os.Getenv("TERM_PROGRAM") == "" &&
		os.Getenv("TERM") == "" {
		return true
	}
	return false
}
