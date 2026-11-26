package compat

import "testing"

// TestSlotCollisionDifferentValues: two components occupying the same slot name
// with different values are incompatible (name-exclusive).
func TestSlotCollisionDifferentValues(t *testing.T) {
	a := comp("a", func(x *Component) { x.Slots = map[string]string{"compositor": "niri"} })
	b := comp("b", func(x *Component) { x.Slots = map[string]string{"compositor": "labwc"} })
	rep, ie := Validate(Input{Selected: []Component{a, b}})
	if ie == nil {
		t.Fatalf("expected slot collision")
	}
	if !hasIssue(rep, CodeSlotCollision) {
		t.Fatalf("expected slot collision issue, got %v", rep.Issues)
	}
}

// TestSlotCollisionSameValue: slot values do NOT allow coexistence; same value
// still collides because the slot NAME is exclusive.
func TestSlotCollisionSameValue(t *testing.T) {
	a := comp("a", func(x *Component) { x.Slots = map[string]string{"compositor": "niri"} })
	b := comp("b", func(x *Component) { x.Slots = map[string]string{"compositor": "niri"} })
	rep, ie := Validate(Input{Selected: []Component{a, b}})
	if ie == nil {
		t.Fatalf("expected slot collision even with equal values")
	}
	if !hasIssue(rep, CodeSlotCollision) {
		t.Fatalf("expected slot collision issue, got %v", rep.Issues)
	}
}

// TestSlotCollisionSelectedVsInstalled: a selected component collides with an
// installed component occupying the same slot.
func TestSlotCollisionSelectedVsInstalled(t *testing.T) {
	a := comp("a", func(x *Component) { x.Slots = map[string]string{"shell": "bash"} })
	b := comp("b", func(x *Component) { x.Slots = map[string]string{"shell": "zsh"} })
	rep, ie := Validate(Input{
		Selected:  []Component{a},
		Installed: []Component{b},
	})
	if ie == nil {
		t.Fatalf("expected selected-vs-installed slot collision")
	}
	if !hasIssue(rep, CodeSlotCollision) {
		t.Fatalf("expected slot collision issue, got %v", rep.Issues)
	}
}

// TestDistinctSlotNamesCoexist: different slot names are independent even when
// the values are equal.
func TestDistinctSlotNamesCoexist(t *testing.T) {
	a := comp("a", func(x *Component) { x.Slots = map[string]string{"compositor": "x", "shell": "y"} })
	rep, ie := Validate(Input{Selected: []Component{a}})
	if ie != nil {
		t.Fatalf("single component occupying multiple distinct slots is valid: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid, got %v", rep.Issues)
	}
}

// TestSlotNamespaceSeparateFromTokenNamespace locks the design that a token
// named "launcher" and a slot named "launcher" do not interact.
func TestSlotNamespaceSeparateFromTokenNamespace(t *testing.T) {
	// A provides the "launcher" token; B occupies the "launcher" slot. They are
	// not the same namespace, so this is valid (no conflict, no collision).
	a := comp("a", func(x *Component) { x.Provides = []string{TokenLauncher} })
	b := comp("b", func(x *Component) { x.Slots = map[string]string{"launcher": "fuzzel"} })
	rep, ie := Validate(Input{Selected: []Component{a, b}})
	if ie != nil {
		t.Fatalf("token and slot namespaces must be independent: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid, got %v", rep.Issues)
	}
}

// TestSlotDeterministicOrdering: same input yields stable issue ordering.
func TestSlotDeterministicOrdering(t *testing.T) {
	mkIn := func() Input {
		z := comp("z", func(x *Component) { x.Slots = map[string]string{"compositor": "niri"} })
		a := comp("a", func(x *Component) { x.Slots = map[string]string{"compositor": "labwc"} })
		m := comp("m", func(x *Component) { x.Slots = map[string]string{"shell": "foo"} })
		return Input{Selected: []Component{z, a, m}}
	}
	ref, _ := Validate(mkIn())
	refCollisions := 0
	for _, iss := range ref.Issues {
		if iss.Code == CodeSlotCollision {
			refCollisions++
		}
	}
	if refCollisions == 0 {
		t.Fatalf("expected at least one slot collision in fixture")
	}
	for i := 0; i < 20; i++ {
		got, _ := Validate(mkIn())
		if !sameIssues(ref.Issues, got.Issues) {
			t.Fatalf("issue order not stable across runs")
		}
	}
}
