package compat

import "testing"

// TestConflictSelectedVsSelected: two selected components, one of which
// declares a conflict on a token the other provides, are incompatible.
func TestConflictSelectedVsSelected(t *testing.T) {
	a := comp("a", func(x *Component) { x.Conflicts = []string{TokenCompositorWayland} })
	b := comp("b", func(x *Component) { x.Provides = []string{TokenCompositorWayland} })
	rep, ie := Validate(Input{Selected: []Component{a, b}})
	if ie == nil {
		t.Fatalf("expected conflict")
	}
	if !hasIssue(rep, CodeConflict) {
		t.Fatalf("expected conflict issue, got %v", rep.Issues)
	}
}

// TestConflictSelectedVsInstalled: a selected component conflicts with an
// already-installed one.
func TestConflictSelectedVsInstalled(t *testing.T) {
	a := comp("a", func(x *Component) { x.Conflicts = []string{TokenGit} })
	b := comp("b", func(x *Component) { x.Provides = []string{TokenGit} })
	rep, ie := Validate(Input{
		Selected:  []Component{a},
		Installed: []Component{b},
	})
	if ie == nil {
		t.Fatalf("expected conflict with installed component")
	}
	if !hasIssue(rep, CodeConflict) {
		t.Fatalf("expected conflict issue, got %v", rep.Issues)
	}
}

// TestConflictInstalledVsSelected is the mirror direction: the installed
// component declares the conflict and the selected provides the token.
func TestConflictInstalledVsSelected(t *testing.T) {
	a := comp("a", func(x *Component) { x.Conflicts = []string{TokenGit} })
	b := comp("b", func(x *Component) { x.Provides = []string{TokenGit} })
	rep, ie := Validate(Input{
		Selected:  []Component{b},
		Installed: []Component{a},
	})
	if ie == nil {
		t.Fatalf("expected conflict")
	}
	if !hasIssue(rep, CodeConflict) {
		t.Fatalf("expected conflict issue, got %v", rep.Issues)
	}
}

// TestConflictSingleSidedDerivedSymmetric: only A declares the conflict; B does
// not declare the reverse. The pair is still detected. This is the locked
// design: single-side declaration, derived symmetric detection.
func TestConflictSingleSidedDerivedSymmetric(t *testing.T) {
	a := comp("a", func(x *Component) { x.Conflicts = []string{TokenLauncher} })
	b := comp("b", func(x *Component) {
		x.Provides = []string{TokenLauncher}
		// B deliberately does NOT declare conflicts on anything.
	})
	rep, ie := Validate(Input{Selected: []Component{a, b}})
	if ie == nil {
		t.Fatalf("expected derived symmetric conflict")
	}
	if !hasIssue(rep, CodeConflict) {
		t.Fatalf("expected conflict issue, got %v", rep.Issues)
	}
}

// TestConflictNoDuplicateReportForPair: a single incompatible pair yields
// exactly one conflict issue, not one per side.
func TestConflictNoDuplicateReportForPair(t *testing.T) {
	a := comp("a", func(x *Component) { x.Conflicts = []string{TokenGit} })
	b := comp("b", func(x *Component) { x.Provides = []string{TokenGit} })
	rep, ie := Validate(Input{Selected: []Component{a, b}})
	if ie == nil {
		t.Fatalf("expected conflict")
	}
	n := 0
	for _, iss := range rep.Issues {
		if iss.Code == CodeConflict {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("expected exactly 1 conflict issue for the pair, got %d", n)
	}
}

// TestConflictComponentsProvidingSameTokenNoDeclarationIsValid: two components
// providing the same token do NOT conflict unless a conflict is declared.
func TestConflictComponentsProvidingSameTokenNoDeclarationIsValid(t *testing.T) {
	a := comp("a", func(x *Component) { x.Provides = []string{TokenTerminal} })
	b := comp("b", func(x *Component) { x.Provides = []string{TokenTerminal} })
	rep, ie := Validate(Input{Selected: []Component{a, b}})
	if ie != nil {
		t.Fatalf("expected valid (no conflict declared), got %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid report, got %v", rep.Issues)
	}
}

// TestSelfConflictPrevented: a component that both provides and conflicts on a
// token must not conflict with itself at validation time. The declaration
// inconsistency itself is reported separately (TestSelfConflictDeclarationError).
func TestSelfConflictPrevented(t *testing.T) {
	a := comp("a", func(x *Component) {
		x.Provides = []string{TokenGit}
		x.Conflicts = []string{TokenGit}
	})
	rep, ie := Validate(Input{Selected: []Component{a}})
	// A lone self-conflicting component must NOT produce a CodeConflict issue
	// (no other component involved).
	if hasIssue(rep, CodeConflict) {
		t.Fatalf("self-conflict must not be reported as a pair conflict: %v", rep.Issues)
	}
	// And the validation is still invalid because the declaration is
	// inconsistent. It should report CodeSelfConflict.
	if ie == nil {
		t.Fatalf("expected declaration inconsistency to be reported")
	}
	if !hasIssue(rep, CodeSelfConflict) {
		t.Fatalf("expected self-conflict declaration issue, got %v", rep.Issues)
	}
}

func hasIssue(rep *CompatibilityReport, code Code) bool {
	if rep == nil {
		return false
	}
	for _, iss := range rep.Issues {
		if iss.Code == code {
			return true
		}
	}
	return false
}

// TestConflictDeterministicOrdering: the same input yields identical issue
// order across repeated runs.
func TestConflictDeterministicOrdering(t *testing.T) {
	mkIn := func() Input {
		c1 := comp("z", func(x *Component) { x.Conflicts = []string{TokenGit, TokenContainer} })
		c2 := comp("a", func(x *Component) { x.Provides = []string{TokenGit} })
		c3 := comp("m", func(x *Component) { x.Provides = []string{TokenContainer} })
		return Input{Selected: []Component{c1, c2, c3}}
	}
	ref, _ := Validate(mkIn())
	for i := 0; i < 20; i++ {
		got, _ := Validate(mkIn())
		if !sameIssues(ref.Issues, got.Issues) {
			t.Fatalf("issue order not stable across runs")
		}
	}
}

func sameIssues(a, b []CompatibilityIssue) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
