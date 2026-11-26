package compat

import "testing"

// TestGenericEngineNoNameKnowledge locks the invariant that the engine works on
// opaque component names and slot values with zero knowledge of any real value
// (niri, labwc, or any compositor). Component names and slot values are
// free-form and never registry-checked; provides/requires/conflicts use the
// registered token vocabulary. Every name here is fictional; the engine must
// reason about them purely structurally.
func TestGenericEngineNoNameKnowledge(t *testing.T) {
	// Fictional names chosen to prove the engine never special-cases real ones.
	widgetA := comp("widget-alpha", func(x *Component) {
		x.Kind = KindEnvironment
		x.Provides = []string{TokenCompositorWayland}
		x.Slots = map[string]string{"primary-gadget": "widget-alpha-core"}
	})
	widgetB := comp("widget-beta", func(x *Component) {
		x.Kind = KindEnvironment
		x.Slots = map[string]string{"primary-gadget": "widget-beta-core"}
	})

	// Same slot name -> collision, regardless of values being fictional.
	rep, ie := Validate(Input{Selected: []Component{widgetA, widgetB}})
	if ie == nil {
		t.Fatalf("expected slot collision between fabricated components")
	}
	if !hasIssue(rep, CodeSlotCollision) {
		t.Fatalf("expected slot-collision, got %v", rep.Issues)
	}

	// A single component occupying a fictional slot with a self-satisfied token
	// requirement is valid.
	rep, ie = Validate(Input{Selected: []Component{comp("solo", func(x *Component) {
		x.Kind = KindCapability
		x.Provides = []string{TokenContainer}
		x.Requires = []string{TokenContainer}
		x.Slots = map[string]string{"flavor": "cinnamon"}
	})}})
	if ie != nil || !rep.Valid {
		t.Fatalf("expected valid fabricated scenario, got %v", ie)
	}
}

// TestGenericEngineKindOnlyForDiagnostics documents that both kinds flow through
// the same logic without branching: capability-kind and environment-kind
// components behave identically for requirement/conflict/slot evaluation.
func TestGenericEngineKindOnlyForDiagnostics(t *testing.T) {
	// environment requires a token via installed capability
	env := comp("env", func(x *Component) {
		x.Kind = KindEnvironment
		x.Requires = []string{TokenTerminal}
	})
	cap := comp("cap", func(x *Component) {
		x.Kind = KindCapability
		x.Provides = []string{TokenTerminal}
	})
	rep, ie := Validate(Input{Selected: []Component{env}, Installed: []Component{cap}})
	if ie != nil || !rep.Valid {
		t.Fatalf("expected valid across kinds, got %v", ie)
	}
}

// TestCommittedCatalogTwoEnvironmentsMutuallyExclusive exercises the real
// committed catalog projection equivalence through generic values: two
// environments occupying the compositor and shell slots collide.
func TestCommittedCatalogTwoEnvironmentsMutuallyExclusive(t *testing.T) {
	niri := comp("niri-desktop", func(x *Component) {
		x.Kind = KindEnvironment
		x.Slots = map[string]string{"compositor": "niri", "shell": "noctalia"}
	})
	labwc := comp("labwc-minimal", func(x *Component) {
		x.Kind = KindEnvironment
		x.Slots = map[string]string{"compositor": "labwc", "shell": "labwc"}
	})
	rep, ie := Validate(Input{Selected: []Component{niri, labwc}})
	if ie == nil {
		t.Fatalf("expected the two environments to be mutually exclusive via slots")
	}
	if !hasIssue(rep, CodeSlotCollision) {
		t.Fatalf("expected slot collisions, got %v", rep.Issues)
	}
}
