package tests_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReadOnlyCommandsWithTempArtifacts is the end-to-end integration check:
// read-only commands run against a temporary catalog and temporary state
// directory, with no reliance on the real system state or Fedora packages.
func TestReadOnlyCommandsWithTempArtifacts(t *testing.T) {
	catalogDir := buildTestCatalog(t)
	stateDir := t.TempDir()

	// Pre-populate state so status reflects a real activation.
	os.MkdirAll(stateDir, 0o755)
	os.WriteFile(filepath.Join(stateDir, "state.json"), []byte(`{
  "schema_version": 1,
  "active_environment": "labwc-minimal",
  "environment_activated_at": "2026-08-28T12:00:00Z",
  "installed_environments": ["labwc-minimal"]
}`), 0o644)

	// Use flags rather than env vars to exercise --catalog-dir/--state-dir.
	out, _, err := runVeilFlags(t, catalogDir, stateDir, "environment", "status")
	if err != nil {
		t.Fatalf("integration status: %v\n%s", err, out)
	}
	if !strings.Contains(out, "labwc-minimal") {
		t.Errorf("expected labwc-minimal active\n%s", out)
	}
}

// TestCorruptedStateCLI reports invalid state rather than crashing.
func TestCorruptedStateCLI(t *testing.T) {
	catalogDir := buildTestCatalog(t)
	stateDir := t.TempDir()
	os.MkdirAll(stateDir, 0o755)
	os.WriteFile(filepath.Join(stateDir, "state.json"), []byte("{broken"), 0o644)

	out, _, err := runVeilFlags(t, catalogDir, stateDir, "environment", "status")
	if err != nil {
		t.Fatalf("expected no error for corrupt state on status, got: %v\n%s", err, out)
	}
	if !strings.Contains(out, "INVALID") {
		t.Errorf("expected INVALID state health\n%s", out)
	}
}

// runVeilFlags runs vein with --catalog-dir and --state-dir flags.
func runVeilFlags(t *testing.T, catalogDir, stateDir string, args ...string) (string, string, error) {
	t.Helper()
	full := append([]string{"--catalog-dir", catalogDir, "--state-dir", stateDir}, args...)
	return runVeil(t, "", "", full...)
}
