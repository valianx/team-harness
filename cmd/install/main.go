// Package main is the team-harness agent installer for the opencode and Codex
// runtimes. Plugin installation remains owned by each runtime's marketplace.
//
// Claude Code installs exclusively through the marketplace plugin
// (/plugin marketplace add valianx/team-harness) — this binary's former CC
// install path (bare invocation, no subcommand) is retired and only prints a
// redirect notice. The manifest engine (`install plan|apply|uninstall
// --runtime opencode`) installs agents and skills, and
// preserves existing MCP registrations in opencode.json and can register
// explicitly selected Context7 or knowledge-graph values. It does not bundle,
// migrate, or provision any external MCP server.
package main

import (
	"fmt"
	"os"
)

// version is injected at build time via -ldflags "-X main.version=2.0.0".
// Note: the value is the BARE semver (no leading "v"). The "v" is added by
// the printf in main(). The release workflow strips the leading "v" from
// the git tag (e.g. v2.0.1 → 2.0.1) before injecting — see release.yml.
var version = "3.60.2"

// claudeDir is ~/.claude
var claudeDir string

func main() {
	parseFlags()

	if dispatchSubcommand() {
		return
	}

	printClaudeCodeRetiredNotice()
}

// printClaudeCodeRetiredNotice tells an operator who ran the bare binary (the
// former Claude Code interactive install) that Claude Code now installs
// exclusively through the marketplace plugin. The binary itself remains the
// agent installer for the opencode and Codex runtimes.
func printClaudeCodeRetiredNotice() {
	fmt.Println("team-harness installer — Claude Code install path retired.")
	fmt.Println()
	fmt.Println("Claude Code now installs exclusively through the marketplace plugin:")
	fmt.Println("  /plugin marketplace add valianx/team-harness")
	fmt.Println("  /plugin install th")
	fmt.Println("  /th:setup")
	fmt.Println()
	fmt.Println("This binary remains the agent installer for opencode and Codex:")
	fmt.Println("  install apply --runtime opencode")
	fmt.Println("  install apply --runtime codex --scope project")
	fmt.Println("Codex plugin installation is separate: use its marketplace commands first.")
}

// parseFlags accepts the legacy --force flag for bootstrap compatibility.
func parseFlags() {
	newArgs := make([]string, 0, len(os.Args))
	for _, a := range os.Args {
		if a != "--force" {
			newArgs = append(newArgs, a)
		}
	}
	os.Args = newArgs
}
