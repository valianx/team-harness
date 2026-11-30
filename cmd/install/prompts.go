package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const snippetMaxLines = 100

// parseSnippetPaste assembles a JSON snippet starting with firstLine, reading
// additional lines from scan until braces balance (or the safety cap is
// reached), then extracts URL + Bearer from
// mcpServers.memory.{url, headers.Authorization}.
//
// On any parse / validation failure the process exits 1 with a helpful
// error message — the user can re-run the installer and paste the URL alone.
func parseSnippetPaste(firstLine string, scan *bufio.Scanner) string {
	var b strings.Builder
	b.WriteString(firstLine)
	depth := strings.Count(firstLine, "{") - strings.Count(firstLine, "}")

	for i := 0; depth > 0 && i < snippetMaxLines; i++ {
		next := readLineFrom(scan)
		b.WriteByte('\n')
		b.WriteString(next)
		depth += strings.Count(next, "{") - strings.Count(next, "}")
	}
	if depth != 0 {
		fmt.Fprintln(os.Stderr, "Error: pasted JSON snippet has unmatched braces.")
		fmt.Fprintln(os.Stderr, "  Re-run the installer and paste the URL alone, or copy the")
		fmt.Fprintln(os.Stderr, "  snippet again from your context-harness-mcp /dashboard.")
		os.Exit(1)
	}

	url, bearer, err := extractFromSnippet(b.String())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: couldn't parse pasted snippet: %s\n", err)
		fmt.Fprintln(os.Stderr, `  Expected format: { "mcpServers": { "memory": { "url": "...", "headers": { "Authorization": "Bearer ..." } } } }`)
		os.Exit(1)
	}
	if err := validateMCPURL(url); err != nil {
		fmt.Fprintf(os.Stderr, "Error: snippet URL %q is invalid: %s\n", url, err)
		os.Exit(1)
	}

	fmt.Printf("  Memory MCP URL: %s (parsed from pasted snippet)\n", url)
	if bearer != "" {
		fmt.Println("  Memory MCP bearer: (parsed from pasted snippet)")
	}
	return url
}

// extractFromSnippet parses a JSON blob and returns the URL + Bearer (without
// the "Bearer " prefix) from mcpServers.memory. The Authorization header is
// optional — empty bearer means the MCP is unauthenticated.
func extractFromSnippet(raw string) (url, bearer string, err error) {
	var parsed map[string]interface{}
	if jsonErr := json.Unmarshal([]byte(raw), &parsed); jsonErr != nil {
		return "", "", jsonErr
	}
	mcps, ok := parsed["mcpServers"].(map[string]interface{})
	if !ok {
		return "", "", fmt.Errorf("missing mcpServers")
	}
	mem, ok := mcps["memory"].(map[string]interface{})
	if !ok {
		return "", "", fmt.Errorf("missing mcpServers.memory")
	}
	url, _ = mem["url"].(string)
	if url == "" {
		return "", "", fmt.Errorf("missing mcpServers.memory.url")
	}
	if headers, ok := mem["headers"].(map[string]interface{}); ok {
		if auth, ok := headers["Authorization"].(string); ok {
			const prefix = "Bearer "
			if strings.HasPrefix(auth, prefix) {
				bearer = strings.TrimSpace(auth[len(prefix):])
			}
		}
	}
	return url, bearer, nil
}

// validateMCPURL returns an error if the URL does not start with http:// or https://.
func validateMCPURL(url string) error {
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return nil
	}
	return fmt.Errorf("must start with http:// or https://")
}
