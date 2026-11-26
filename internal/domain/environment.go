package domain

import "fmt"

// EnvironmentMetadata holds the identity fields for an environment.
type EnvironmentMetadata struct {
	Name        string `yaml:"name"`
	DisplayName string `yaml:"display_name"`
	Description string `yaml:"description"`
}

// EnvironmentHook is a declarative hook invocation owned by an environment
// manifest/RPM. The engine executes it generically; it never branches on the
// environment or compositor name. Commands are executed only if they are
// RPM-owned, root-owned, and not writable by group/others.
type EnvironmentHook struct {
	Phase   string   `yaml:"phase"`
	Command string   `yaml:"command"`
	Args    []string `yaml:"args,omitempty"`
	Timeout string   `yaml:"timeout,omitempty"` // Go duration string; empty = engine default
}

// EnvironmentConfigAction is a generic configuration action scoped to an
// environment. Content lives in environment-owned assets; the engine applies
// actions by type without name branching.
type EnvironmentConfigAction struct {
	Type          string `yaml:"type"`
	Target        string `yaml:"target"`
	Owner         string `yaml:"owner,omitempty"`
	Mode          string `yaml:"mode,omitempty"`
	ContentSource string `yaml:"content_source"`
	Order         int    `yaml:"order"`
}

// EnvironmentSpec captures declarative environment-definition data.
//
// The compatibility fields (provides/requires/conflicts/slots) are stored and
// loaded as data in Phase 0 only. Their semantics are defined in Phase 1.
type EnvironmentSpec struct {
	Compositor     string            `yaml:"compositor"`
	Shell          string            `yaml:"shell"`
	SessionFile    string            `yaml:"session_file"`
	RpmName        string            `yaml:"rpm_name"`
	Provides       []string          `yaml:"provides"`
	Requires       []string          `yaml:"requires"`
	Conflicts      []string          `yaml:"conflicts"`
	Slots          map[string]string `yaml:"slots"`
	IdentityAssets map[string]string `yaml:"identity_assets"`
	// Packages is the explicit, source-of-truth RPM package list for this
	// environment (Phase 2, D4). It is REQUIRED: an environment with no
	// packages is a catalog validation error, never auto-derived.
	Packages []string `yaml:"packages"`
	// Hooks are the environment's declarative lifecycle hooks (Phase 2).
	Hooks []EnvironmentHook `yaml:"hooks,omitempty"`
	// ConfigActions are the environment's generic configuration actions.
	ConfigActions []EnvironmentConfigAction `yaml:"config_actions,omitempty"`
}

// Environment is the domain model for an installable desktop environment.
type Environment struct {
	Envelope `yaml:",inline"`
	Metadata EnvironmentMetadata `yaml:"metadata"`
	Spec     EnvironmentSpec     `yaml:"spec"`
}

// Validate checks required fields and invariants for an environment.
func (e *Environment) Validate() error {
	if e.SchemaVersion != CurrentSchemaVersion {
		return fmt.Errorf("environment %q: unsupported schema_version %d", e.Metadata.Name, e.SchemaVersion)
	}
	if e.Kind != KindEnvironment {
		return fmt.Errorf("environment %q: kind must be %q, got %q", e.Metadata.Name, KindEnvironment, e.Kind)
	}
	if e.Metadata.Name == "" {
		return fmt.Errorf("environment: metadata.name is required")
	}
	if e.Metadata.DisplayName == "" {
		return fmt.Errorf("environment %q: metadata.display_name is required", e.Metadata.Name)
	}
	if e.Spec.Compositor == "" {
		return fmt.Errorf("environment %q: spec.compositor is required", e.Metadata.Name)
	}
	if e.Spec.Shell == "" {
		return fmt.Errorf("environment %q: spec.shell is required", e.Metadata.Name)
	}
	if len(e.Spec.Packages) == 0 {
		return fmt.Errorf("environment %q: spec.packages is required (source of truth; never auto-derived)", e.Metadata.Name)
	}
	return nil
}

// Name returns the canonical environment name.
func (e *Environment) Name() string { return e.Metadata.Name }
