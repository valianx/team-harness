package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// writeAtomicSecret writes payload to path via a temp-file-then-rename for
// atomicity. The temp file is created at 0o600 (os.CreateTemp default) because
// the payload contains bearer tokens and API keys; the mode is preserved
// through the rename, so the live file is also 0o600 on POSIX.
func writeAtomicSecret(path string, payload []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".claude.json.tmp-*")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("rename to dest: %w", err)
	}
	return nil
}

// jsonValueContains implements the desired-subset comparison used by MCP
// reconciliation. JSON objects recurse by key so an operator-owned nested
// member (for example headers.X-Custom) does not make an otherwise matching
// entry look changed. Arrays and scalar values remain exact JSON values.
func jsonValueContains(existing, desired interface{}) bool {
	desiredObject, isObject := desired.(map[string]interface{})
	if isObject {
		existingObject, ok := existing.(map[string]interface{})
		if !ok {
			return false
		}
		for key, desiredValue := range desiredObject {
			existingValue, ok := existingObject[key]
			if !ok || !jsonValueContains(existingValue, desiredValue) {
				return false
			}
		}
		return true
	}

	desiredBytes, err := json.Marshal(desired)
	if err != nil {
		return false
	}
	existingBytes, err := json.Marshal(existing)
	if err != nil {
		return false
	}
	return string(desiredBytes) == string(existingBytes)
}
