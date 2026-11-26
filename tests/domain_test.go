package tests_test

import (
	"testing"

	"github.com/Shreyas0047/veilbox/v3/internal/domain"
)

// TestDomainRoundTrip validates a representative object of each kind through
// the domain validation surface. The exhaustive validation matrix lives in the
// co-located internal tests; these confirm the public API is usable here.
func TestDomainRoundTrip(t *testing.T) {
	p := &domain.Profile{
		Envelope: domain.Envelope{SchemaVersion: domain.CurrentSchemaVersion, Kind: domain.KindProfile},
		Metadata: domain.ProfileMetadata{Name: "sre", DisplayName: "SRE"},
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("profile validate: %v", err)
	}

	c := &domain.Capability{
		Envelope: domain.Envelope{SchemaVersion: domain.CurrentSchemaVersion, Kind: domain.KindCapability},
		Metadata: domain.CapabilityMetadata{Name: "cloud", DisplayName: "Cloud", Tier: domain.TierPlanned},
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("capability validate: %v", err)
	}
	if !c.IsPlanned() {
		t.Error("cloud should be planned")
	}

	e := &domain.Environment{
		Envelope: domain.Envelope{SchemaVersion: domain.CurrentSchemaVersion, Kind: domain.KindEnvironment},
		Metadata: domain.EnvironmentMetadata{Name: "labwc-minimal", DisplayName: "Labwc"},
		Spec:     domain.EnvironmentSpec{Compositor: "labwc", Shell: "labwc", Packages: []string{"veilbox-experience-labwc-minimal"}},
	}
	if err := e.Validate(); err != nil {
		t.Fatalf("environment validate: %v", err)
	}
}

func TestDomainStateEmptyValid(t *testing.T) {
	s := domain.NewState()
	if err := s.Validate(); err != nil {
		t.Fatalf("empty state should be valid: %v", err)
	}
}
