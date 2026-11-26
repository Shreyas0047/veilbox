package domain

import (
	"fmt"
	"sort"
	"time"
)

// StateSchemaVersion is the schema of the persistent state file.
const StateSchemaVersion = 1

// State is the authoritative persistent record for Veilbox v3.
//
// Architectural rule: `ActiveEnvironment` recorded in State is the authority
// for the active environment. The running compositor/graphical session is NOT
// authoritative and is never inspected to determine activation.
//
// Rebuild decision: the exact historical state schema and filename are UNKNOWN.
// These fields are the minimal set required by Phase 0 and the later lifecycle
// phases. They are rebuild design decisions, NOT recovered historical details.
type State struct {
	SchemaVersion          int      `json:"schema_version"`
	ActiveEnvironment      string   `json:"active_environment,omitempty"`
	EnvironmentActivatedAt string   `json:"environment_activated_at,omitempty"`
	InstalledEnvironments  []string `json:"installed_environments,omitempty"`
	Profile                string   `json:"profile,omitempty"`
	Capabilities           []string `json:"capabilities,omitempty"`
	LastUpdateCheck        string   `json:"last_update_check,omitempty"`
}

// NewState returns an empty, valid, default state record.
func NewState() *State {
	return &State{SchemaVersion: StateSchemaVersion}
}

// IsActive reports whether an environment is recorded as active.
func (s *State) IsActive() bool { return s.ActiveEnvironment != "" }

// Validate checks internal consistency of the state record.
//
// An empty state (no active environment, no installed environments) is valid.
func (s *State) Validate() error {
	if s.SchemaVersion != StateSchemaVersion {
		return fmt.Errorf("unsupported state schema_version %d (want %d)", s.SchemaVersion, StateSchemaVersion)
	}

	installed := make(map[string]bool, len(s.InstalledEnvironments))
	for _, name := range s.InstalledEnvironments {
		installed[name] = true
	}

	if s.ActiveEnvironment != "" {
		if !installed[s.ActiveEnvironment] {
			return fmt.Errorf("active_environment %q is not in installed_environments", s.ActiveEnvironment)
		}
	}

	if s.EnvironmentActivatedAt != "" {
		if _, err := time.Parse(time.RFC3339, s.EnvironmentActivatedAt); err != nil {
			return fmt.Errorf("environment_activated_at %q is not valid RFC3339: %w", s.EnvironmentActivatedAt, err)
		}
	}

	return nil
}

// Normalize sorts the slice fields for deterministic persistence.
func (s *State) Normalize() {
	sort.Strings(s.InstalledEnvironments)
	sort.Strings(s.Capabilities)
}
