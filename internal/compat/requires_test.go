package compat

import "testing"

func comp(name string, mut ...func(*Component)) Component {
	c := Component{Name: name, Kind: KindCapability}
	for _, m := range mut {
		m(&c)
	}
	return c
}

func TestRequirementSatisfiedBySelfProvision(t *testing.T) {
	// A component that requires a token it also provides satisfies itself.
	c := comp("container", func(x *Component) {
		x.Provides = []string{TokenContainer}
		x.Requires = []string{TokenContainer}
	})
	rep, ie := Validate(Input{Selected: []Component{c}})
	if ie != nil {
		t.Fatalf("unexpected incompatibility: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid report, got issues: %v", rep.Issues)
	}
}

func TestSelectedSatisfiesAnotherSelected(t *testing.T) {
	env := comp("env", func(x *Component) {
		x.Kind = KindEnvironment
		x.Requires = []string{TokenTerminal}
	})
	term := comp(TokenTerminal, func(x *Component) {
		x.Provides = []string{TokenTerminal}
	})
	rep, ie := Validate(Input{Selected: []Component{env, term}})
	if ie != nil {
		t.Fatalf("unexpected incompatibility: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid, got: %v", rep.Issues)
	}
}

func TestInstalledSatisfiesSelectedRequirement(t *testing.T) {
	env := comp("env", func(x *Component) {
		x.Kind = KindEnvironment
		x.Requires = []string{TokenTerminal}
	})
	installedTerm := comp(TokenTerminal, func(x *Component) {
		x.Provides = []string{TokenTerminal}
	})
	rep, ie := Validate(Input{
		Selected:  []Component{env},
		Installed: []Component{installedTerm},
	})
	if ie != nil {
		t.Fatalf("unexpected incompatibility: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid, got: %v", rep.Issues)
	}
}

func TestMissingRequirementDetected(t *testing.T) {
	env := comp("env", func(x *Component) {
		x.Kind = KindEnvironment
		x.Requires = []string{TokenTerminal}
	})
	rep, ie := Validate(Input{Selected: []Component{env}})
	if ie == nil {
		t.Fatalf("expected an incompatibility error")
	}
	if rep.Valid {
		t.Fatalf("expected invalid report")
	}
	found := false
	for _, iss := range rep.Issues {
		if iss.Code == CodeUnsatisfiedRequirement && iss.Token == TokenTerminal {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected unsatisfied-requirement issue for terminal, got %v", rep.Issues)
	}
}

func TestMultipleRequirements(t *testing.T) {
	ide := comp("ide", func(x *Component) {
		x.Requires = []string{TokenEditor, TokenGit, TokenContainer}
	})
	editor := comp(TokenEditor, func(x *Component) { x.Provides = []string{TokenEditor} })
	rep, ie := Validate(Input{Selected: []Component{ide, editor}})
	if ie == nil {
		t.Fatalf("expected incompatibility for unmet git/container")
	}
	// Exactly two unmet requirement issues, one per missing token, none for editor.
	unmet := 0
	for _, iss := range rep.Issues {
		if iss.Code == CodeUnsatisfiedRequirement {
			unmet++
		}
	}
	if unmet != 2 {
		t.Fatalf("expected exactly 2 unmet requirements, got %d (%v)", unmet, rep.Issues)
	}
}

func TestMultipleProvidersSatisfyRequirement(t *testing.T) {
	// Two providers of the same token still satisfy a single requirement once.
	consumer := comp("consumer", func(x *Component) { x.Requires = []string{TokenTerminal} })
	p1 := comp("term-a", func(x *Component) { x.Provides = []string{TokenTerminal} })
	p2 := comp("term-b", func(x *Component) { x.Provides = []string{TokenTerminal} })
	rep, ie := Validate(Input{Selected: []Component{consumer, p1, p2}})
	if ie != nil {
		t.Fatalf("expected valid; multiple providers should satisfy, got: %v", ie)
	}
	if !rep.Valid {
		t.Fatalf("expected valid report, got %v", rep.Issues)
	}
}
