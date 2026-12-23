package tests_test

import (
	"errors"
	"testing"

	"github.com/Shreyas0047/veilbox/v3/internal/compat"
)

func lookupComp(t *testing.T, comps []compat.Component, name string) compat.Component {
	t.Helper()
	for _, c := range comps {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("component %q not found in projection", name)
	return compat.Component{}
}

// TestCatalogCompatDeclarationValid verifies the committed catalog passes the
// Phase 1 compatibility declaration check (all tokens registered, slots valid)
// and projects to exactly 14 components (12 capabilities + 2 environments).
func TestCatalogCompatDeclarationValid(t *testing.T) {
	c := loadCommittedCatalog(t)
	if err := c.ValidateCompat(); err != nil {
		t.Fatalf("committed catalog failed compat declaration validation: %v", err)
	}
	comps := c.ToComponents()
	if len(comps) != 14 {
		t.Fatalf("expected 14 compat components (12 caps + 2 envs), got %d", len(comps))
	}
}

// TestCatalogFullSelectedSetValid: selecting one environment plus all capabilities
// (a realistic target configuration) passes compatibility validation as a preflight.
func TestCatalogFullSelectedSetValid(t *testing.T) {
	c := loadCommittedCatalog(t)
	comps := c.ToComponents()

	selected := []compat.Component{
		lookupComp(t, comps, "niri-desktop"),
		lookupComp(t, comps, "terminal"),
		lookupComp(t, comps, "editor"),
		lookupComp(t, comps, "git"),
		lookupComp(t, comps, "container"),
		lookupComp(t, comps, "cloud"),
		lookupComp(t, comps, "kubernetes"),
		lookupComp(t, comps, "iac"),
		lookupComp(t, comps, "observability"),
		lookupComp(t, comps, "networking"),
		lookupComp(t, comps, "security"),
		lookupComp(t, comps, "runtimes"),
		lookupComp(t, comps, "ai"),
	}

	rep, ie := compat.Validate(compat.Input{Selected: selected})
	if ie != nil {
		t.Fatalf("preflight should pass for niri-desktop + 5 capabilities: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid report, got %v", rep.Issues)
	}

	// Same for the other environment.
	selected[0] = lookupComp(t, comps, "labwc-minimal")
	rep, ie = compat.Validate(compat.Input{Selected: selected})
	if ie != nil {
		t.Fatalf("preflight should pass for labwc-minimal + 5 capabilities: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid report, got %v", rep.Issues)
	}
}

// TestCatalogTwoEnvironmentsIncompatible: selecting both environments in one
// install set is incompatible via their shared exclusive slots, and the failure
// is detectable as a compatibility error before any mutation.
func TestCatalogTwoEnvironmentsIncompatible(t *testing.T) {
	c := loadCommittedCatalog(t)
	comps := c.ToComponents()

	selected := []compat.Component{
		lookupComp(t, comps, "niri-desktop"),
		lookupComp(t, comps, "labwc-minimal"),
	}

	rep, ie := compat.Validate(compat.Input{Selected: selected})
	if ie == nil {
		t.Fatalf("expected the two environments to be incompatible")
	}
	if !errors.Is(ie, compat.ErrIncompatible) {
		t.Fatalf("expected compatibility failure sentinel")
	}
	found := false
	for _, iss := range rep.Issues {
		if iss.Code == compat.CodeSlotCollision {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected slot-collision issues, got %v", rep.Issues)
	}
}

// TestCatalogInstalledInterfacePreflight: a selected environment whose
// requirements are satisfied by already-installed capabilities is valid.
func TestCatalogInstalledInterfacePreflight(t *testing.T) {
	c := loadCommittedCatalog(t)
	comps := c.ToComponents()

	selected := []compat.Component{lookupComp(t, comps, "niri-desktop")}
	installed := []compat.Component{
		lookupComp(t, comps, "terminal"),
	}

	rep, ie := compat.Validate(compat.Input{Selected: selected, Installed: installed})
	if ie != nil {
		t.Fatalf("expected compatible with installed terminal: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid report, got %v", rep.Issues)
	}
}
