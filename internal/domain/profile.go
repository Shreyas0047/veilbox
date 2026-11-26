package domain

import (
	"fmt"
)

// ProfileMetadata holds the identity fields for a profile.
type ProfileMetadata struct {
	Name        string `yaml:"name"`
	DisplayName string `yaml:"display_name"`
	Description string `yaml:"description"`
}

// WorkspacePreferences declares lightweight per-profile workspace defaults.
//
// Phase 0 stores these declaratively; the onboarding wizard (a later phase)
// is responsible for applying them. Only bash is currently validated as a
// supported shell.
type WorkspacePreferences struct {
	Terminal string `yaml:"terminal,omitempty"`
	Editor   string `yaml:"editor,omitempty"`
	Shell    string `yaml:"shell,omitempty"`
}

// ProfileSpec captures the capabilities a profile recommends.
type ProfileSpec struct {
	RecommendedCapabilities []string             `yaml:"recommended_capabilities"`
	OptionalCapabilities    []string             `yaml:"optional_capabilities"`
	WorkspacePreferences    WorkspacePreferences `yaml:"workspace_preferences"`
}

// Profile is the domain model for a user role.
//
// Rebuild decision: only the fields above are defined for Phase 0. The exact
// historical schema is UNKNOWN; this is the minimal set needed by the Phase 0
// catalog and onboarding-later foundation.
type Profile struct {
	Envelope `yaml:",inline"`
	Metadata ProfileMetadata `yaml:"metadata"`
	Spec     ProfileSpec     `yaml:"spec"`
}

// Validate checks required fields and invariants for a profile.
func (p *Profile) Validate() error {
	if p.SchemaVersion != CurrentSchemaVersion {
		return fmt.Errorf("profile %q: unsupported schema_version %d", p.Metadata.Name, p.SchemaVersion)
	}
	if p.Kind != KindProfile {
		return fmt.Errorf("profile %q: kind must be %q, got %q", p.Metadata.Name, KindProfile, p.Kind)
	}
	if p.Metadata.Name == "" {
		return fmt.Errorf("profile: metadata.name is required")
	}
	if p.Metadata.DisplayName == "" {
		return fmt.Errorf("profile %q: metadata.display_name is required", p.Metadata.Name)
	}
	if shell := p.Spec.WorkspacePreferences.Shell; shell != "" && shell != "bash" {
		return fmt.Errorf("profile %q: unsupported shell %q (only bash is supported in Phase 0)", p.Metadata.Name, shell)
	}
	return nil
}

// Name returns the canonical profile name.
func (p *Profile) Name() string { return p.Metadata.Name }
