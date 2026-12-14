package main

// tokenMode controls whether secrets are written as literal values or as
// {env:VAR} references in the opencode.json MCP entries.
type tokenMode int

const (
	// tokenModeEnvRef is the default: secrets are written as {env:VAR} references.
	// opencode resolves the env var at runtime (SEC-OC-R1 preserved).
	tokenModeEnvRef tokenMode = iota

	// tokenModeLiteral writes caller-supplied literal secret values into
	// opencode.json. It is opt-in; the normal setup path remains env-ref.
	tokenModeLiteral
)

// opencodeMCPSecrets carries the literal token values for the tokenModeLiteral
// path. It is transient and passed only by an explicit caller that chooses
// literal output; the normal setup path uses tokenModeEnvRef.
type opencodeMCPSecrets struct {
	MemoryBearer string
	Context7Key  string
}
