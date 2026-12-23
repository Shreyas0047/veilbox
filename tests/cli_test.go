package tests_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvironmentList(t *testing.T) {
	catalogDir := buildTestCatalog(t)
	stateDir := t.TempDir()
	out, _, err := runVeil(t, catalogDir, stateDir, "environment", "list")
	if err != nil {
		t.Fatalf("environment list: %v\n%s", err, out)
	}
	for _, want := range []string{"niri-desktop", "labwc-minimal", "COMPOSITOR", "SHELL"} {
		if !strings.Contains(out, want) {
			t.Errorf("environment list output missing %q\n%s", want, out)
		}
	}
}

func TestEnvironmentInfo(t *testing.T) {
	catalogDir := buildTestCatalog(t)
	stateDir := t.TempDir()
	out, _, err := runVeil(t, catalogDir, stateDir, "environment", "info", "niri-desktop")
	if err != nil {
		t.Fatalf("environment info: %v\n%s", err, out)
	}
	for _, want := range []string{
		"Name:        niri-desktop",
		"Compositor:  niri",
		"Shell:       noctalia",
		"Session:     niri.desktop",
		"RPM:         veilbox-experience-niri-desktop",
		"Requires:    [terminal]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("environment info output missing %q\n%s", want, out)
		}
	}
}

func TestEnvironmentInfoUnknown(t *testing.T) {
	catalogDir := buildTestCatalog(t)
	stateDir := t.TempDir()
	_, stderr, err := runVeil(t, catalogDir, stateDir, "environment", "info", "nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown environment")
	}
	if !strings.Contains(stderr, "not found") {
		t.Errorf("expected 'not found' error, got: %s", stderr)
	}
}

func TestEnvironmentStatusAbsent(t *testing.T) {
	catalogDir := buildTestCatalog(t)
	stateDir := t.TempDir()
	out, _, err := runVeil(t, catalogDir, stateDir, "environment", "status")
	if err != nil {
		t.Fatalf("environment status: %v\n%s", err, out)
	}
	for _, want := range []string{"State File", "ABSENT", "Active Environment"} {
		if !strings.Contains(out, want) {
			t.Errorf("environment status output missing %q\n%s", want, out)
		}
	}
}

func TestEnvironmentStatusWithState(t *testing.T) {
	catalogDir := buildTestCatalog(t)
	stateDir := t.TempDir()
	os.MkdirAll(stateDir, 0o755)
	os.WriteFile(filepath.Join(stateDir, "state.json"), []byte(`{
  "schema_version": 1,
  "active_environment": "niri-desktop",
  "environment_activated_at": "2026-08-28T12:00:00Z",
  "installed_environments": ["niri-desktop"]
}`), 0o644)

	out, _, err := runVeil(t, catalogDir, stateDir, "environment", "status")
	if err != nil {
		t.Fatalf("environment status: %v\n%s", err, out)
	}
	for _, want := range []string{"State Health:            OK", "niri-desktop (activated"} {
		if !strings.Contains(out, want) {
			t.Errorf("environment status output missing %q\n%s", want, out)
		}
	}
}

func TestStatusOverview(t *testing.T) {
	catalogDir := buildTestCatalog(t)
	stateDir := t.TempDir()
	out, _, err := runVeil(t, catalogDir, stateDir, "status")
	if err != nil {
		t.Fatalf("status: %v\n%s", err, out)
	}
	for _, want := range []string{
		"Veilbox — Fedora AI-Native Workstation",
		"Implementation Phase:   1.0 (Vibe-Coder Workstation)",
		"Known Profiles:         5",
		"Known Capabilities:     5",
		"Known Environments:     2",
		"Planned Capabilities:   cloud",
		"State Health:           ABSENT",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status output missing %q\n%s", want, out)
		}
	}
}

func TestStatusUsesTempState(t *testing.T) {
	// Ensure status outputs the temp state file path, not /var/lib/veilbox.
	catalogDir := buildTestCatalog(t)
	stateDir := t.TempDir()
	out, _, err := runVeil(t, catalogDir, stateDir, "status")
	if err != nil {
		t.Fatalf("status: %v\n%s", err, out)
	}
	if strings.Contains(out, "/var/lib/veilbox") {
		t.Errorf("status must not resolve to real system state dir\n%s", out)
	}
	if !strings.Contains(out, stateDir) {
		t.Errorf("status should report temp state dir %q\n%s", stateDir, out)
	}
}
