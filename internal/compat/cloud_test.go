package compat

import "testing"

// TestCloudPlannedProvidesCloud locks the Phase 1 rebuild decision that a
// capability with tier=planned provides its token for compatibility purposes.
// The compat engine does not receive tier/payload metadata; the catalog
// projection supplies `cloud` as a provided token regardless of planned status.
func TestCloudPlannedProvidesCloud(t *testing.T) {
	cloud := comp(TokenCloud, func(x *Component) {
		x.Provides = []string{TokenCloud}
	})
	rep, ie := Validate(Input{Selected: []Component{cloud}})
	if ie != nil {
		t.Fatalf("unexpected incompatibility: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid, got %v", rep.Issues)
	}
}

// TestPlannedCapabilitySatisfiesRequirement locks the decision that a planned
// capability satisfies `requires: [cloud]`. rpm_payload=false is a delivery
// concern in later phases and must have no effect on token satisfaction here.
func TestPlannedCapabilitySatisfiesRequirement(t *testing.T) {
	consumer := comp("cloud-consumer", func(x *Component) {
		x.Requires = []string{TokenCloud}
	})
	cloud := comp(TokenCloud, func(x *Component) {
		x.Provides = []string{TokenCloud}
	})
	rep, ie := Validate(Input{Selected: []Component{consumer, cloud}})
	if ie != nil {
		t.Fatalf("unexpected incompatibility: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid report, got %v", rep.Issues)
	}
}

// TestRpmPayloadNotConsulted documents that the engine's Component type does
// not even model rpm_payload, so payload can never influence satisfaction.
func TestRpmPayloadNotConsulted(t *testing.T) {
	// There is no rpm_payload field on Component; token satisfaction is purely
	// declarative. This test asserts the generic component carries no such
	// field by construction (compile-time), and that a component that only
	// provides a token is valid on its own.
	a := comp(TokenCloud, func(x *Component) { x.Provides = []string{TokenCloud} })
	rep, ie := Validate(Input{Selected: []Component{a}})
	if ie != nil || !rep.Valid {
		t.Fatalf("expected valid; payload must be irrelevant: %v", ie)
	}
}
