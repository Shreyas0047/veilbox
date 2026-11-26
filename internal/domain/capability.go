package domain

import "fmt"

// Capability tier values.
const (
	TierImplemented = "implemented"
	TierPlanned     = "planned"
)

// CapabilityMetadata holds the identity fields for a capability.
type CapabilityMetadata struct {
	Name        string `yaml:"name"`
	DisplayName string `yaml:"display_name"`
	Domain      string `yaml:"domain"`
	Tier        string `yaml:"tier"`
}

// CapabilitySpec captures declarative compatibility metadata and payload info.
//
// These fields are stored and loaded as data in Phase 0 only. The compatibility
// semantics (token resolution, conflicts, slots) are defined in Phase 1 and are
// NOT evaluated here.
type CapabilitySpec struct {
	Provides    []string `yaml:"provides"`
	Requires    []string `yaml:"requires"`
	Conflicts   []string `yaml:"conflicts"`
	RpmPayload  bool     `yaml:"rpm_payload"`
	Description string   `yaml:"description"`
	// Packages is the explicit, source-of-truth RPM package list for this
	// capability (Phase 2, D4). Resolution NEVER auto-derives from names.
	// Planned capabilities must declare no payload packages.
	Packages []string `yaml:"packages,omitempty"`
}

// Capability is the domain model for a provisioning capability.
type Capability struct {
	Envelope `yaml:",inline"`
	Metadata CapabilityMetadata `yaml:"metadata"`
	Spec     CapabilitySpec     `yaml:"spec"`
}

// Validate checks required fields and invariants for a capability.
func (c *Capability) Validate() error {
	if c.SchemaVersion != CurrentSchemaVersion {
		return fmt.Errorf("capability %q: unsupported schema_version %d", c.Metadata.Name, c.SchemaVersion)
	}
	if c.Kind != KindCapability {
		return fmt.Errorf("capability %q: kind must be %q, got %q", c.Metadata.Name, KindCapability, c.Kind)
	}
	if c.Metadata.Name == "" {
		return fmt.Errorf("capability: metadata.name is required")
	}
	if c.Metadata.DisplayName == "" {
		return fmt.Errorf("capability %q: metadata.display_name is required", c.Metadata.Name)
	}
	switch c.Metadata.Tier {
	case TierImplemented, TierPlanned:
	default:
		return fmt.Errorf("capability %q: invalid tier %q", c.Metadata.Name, c.Metadata.Tier)
	}
	if c.Metadata.Tier == TierImplemented && !c.Spec.RpmPayload && len(c.Spec.Packages) > 0 {
		return fmt.Errorf("capability %q: declares packages but rpm_payload is false", c.Metadata.Name)
	}
	if c.Metadata.Tier == TierPlanned && len(c.Spec.Packages) > 0 {
		return fmt.Errorf("capability %q: planned capabilities must not declare packages", c.Metadata.Name)
	}
	if c.Metadata.Tier == TierImplemented && c.Spec.RpmPayload && len(c.Spec.Packages) == 0 {
		return fmt.Errorf("capability %q: rpm_payload is true but no explicit packages declared", c.Metadata.Name)
	}
	return nil
}

// IsPlanned reports whether the capability is not yet implemented.
func (c *Capability) IsPlanned() bool { return c.Metadata.Tier == TierPlanned }

// Name returns the canonical capability name.
func (c *Capability) Name() string { return c.Metadata.Name }
