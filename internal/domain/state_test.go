package domain

import "testing"

func TestStateValidateEmptyIsValid(t *testing.T) {
	s := NewState()
	if err := s.Validate(); err != nil {
		t.Fatalf("empty state should be valid, got: %v", err)
	}
}

func TestStateValidateUnsupportedSchema(t *testing.T) {
	s := &State{SchemaVersion: 99}
	if err := s.Validate(); err == nil {
		t.Fatal("expected error for unsupported schema version")
	}
}

func TestStateValidateActiveNotInstalled(t *testing.T) {
	s := &State{
		SchemaVersion:     StateSchemaVersion,
		ActiveEnvironment: "niri-desktop",
	}
	if err := s.Validate(); err == nil {
		t.Fatal("expected error: active env not in installed environments")
	}
}

func TestStateValidateActiveInstalled(t *testing.T) {
	s := &State{
		SchemaVersion:         StateSchemaVersion,
		ActiveEnvironment:     "niri-desktop",
		InstalledEnvironments: []string{"niri-desktop"},
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("expected valid state, got: %v", err)
	}
}

func TestStateValidateInvalidTimestamp(t *testing.T) {
	s := &State{
		SchemaVersion:          StateSchemaVersion,
		ActiveEnvironment:      "niri-desktop",
		InstalledEnvironments:  []string{"niri-desktop"},
		EnvironmentActivatedAt: "not-a-timestamp",
	}
	if err := s.Validate(); err == nil {
		t.Fatal("expected error for invalid timestamp")
	}
}

func TestStateValidateValidTimestamp(t *testing.T) {
	s := &State{
		SchemaVersion:          StateSchemaVersion,
		ActiveEnvironment:      "niri-desktop",
		InstalledEnvironments:  []string{"niri-desktop"},
		EnvironmentActivatedAt: "2026-08-28T12:00:00Z",
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("expected valid state, got: %v", err)
	}
}

func TestStateNormalizeSorts(t *testing.T) {
	s := &State{
		SchemaVersion:         StateSchemaVersion,
		InstalledEnvironments: []string{"labwc-minimal", "niri-desktop"},
		Capabilities:          []string{"z", "a", "m"},
	}
	s.Normalize()
	if s.InstalledEnvironments[0] != "labwc-minimal" || s.Capabilities[0] != "a" {
		t.Fatalf("expected sorted slices, got %v / %v", s.InstalledEnvironments, s.Capabilities)
	}
}
