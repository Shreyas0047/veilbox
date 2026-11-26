package compat

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestCollectAllErrors: a fixture with multiple distinct problems reports all
// of them in a single run rather than fail-fast.
func TestCollectAllErrors(t *testing.T) {
	// - "env" requires a token nothing provides (unsatisfied)
	// - "a" declares a token not in the registry (unknown)
	// - "env" and "env2" collide on the "shell" slot (collision)
	// - "a" conflicts via a token "b" provides (conflict)
	env := comp("env", func(x *Component) {
		x.Kind = KindEnvironment
		x.Requires = []string{TokenDesktopEnvironment}
		x.Slots = map[string]string{"shell": "s1"}
	})
	env2 := comp("env2", func(x *Component) {
		x.Slots = map[string]string{"shell": "s2"}
	})
	bad := comp("a", func(x *Component) {
		x.Provides = []string{"not-a-real-token"}
		x.Conflicts = []string{TokenGit}
	})
	b := comp("b", func(x *Component) { x.Provides = []string{TokenGit} })

	rep, ie := Validate(Input{Selected: []Component{env, env2, bad, b}})
	if ie == nil {
		t.Fatalf("expected incompatible result")
	}
	got := map[Code]int{}
	for _, iss := range rep.Issues {
		got[iss.Code]++
	}
	if got[CodeUnknownToken] < 1 {
		t.Errorf("expected unknown-token issue, got %v", got)
	}
	if got[CodeUnsatisfiedRequirement] < 1 {
		t.Errorf("expected unsatisfied-requirement issue, got %v", got)
	}
	if got[CodeSlotCollision] < 1 {
		t.Errorf("expected slot-collision issue, got %v", got)
	}
	if got[CodeConflict] < 1 {
		t.Errorf("expected conflict issue, got %v", got)
	}
}

// TestStableIssueOrderAcrossRuns: identical inputs always produce identical,
// deterministically-ordered issue lists.
func TestStableIssueOrderAcrossRuns(t *testing.T) {
	mkIn := func() Input {
		env := comp("env", func(x *Component) {
			x.Kind = KindEnvironment
			x.Requires = []string{TokenTerminal, TokenContainer}
			x.Slots = map[string]string{"compositor": "niri", "shell": "noctalia"}
		})
		term := comp(TokenTerminal, func(x *Component) { x.Provides = []string{TokenTerminal} })
		other := comp("other", func(x *Component) {
			x.Slots = map[string]string{"compositor": "labwc"}
		})
		return Input{Selected: []Component{env, term, other}}
	}
	ref, _ := Validate(mkIn())
	if ref.Valid {
		t.Fatalf("fixture should be invalid (missing container, slot collision)")
	}
	// Run many times with same construction order; must be byte-identical.
	for i := 0; i < 25; i++ {
		got, _ := Validate(mkIn())
		if !sameIssues(ref.Issues, got.Issues) {
			t.Fatalf("issue order not stable across runs")
		}
		if FormatIssues(ref) != FormatIssues(got) {
			t.Fatalf("formatted output not stable across runs")
		}
	}
}

// TestStableFormattedOutputIsGolden: lock the exact deterministic rendering for
// a small fixture so output regressions are caught.
func TestStableFormattedOutputIsGolden(t *testing.T) {
	a := comp("a", func(x *Component) { x.Conflicts = []string{TokenGit} })
	b := comp("b", func(x *Component) { x.Provides = []string{TokenGit} })
	rep, _ := Validate(Input{Selected: []Component{a, b}})
	got := FormatIssues(rep)
	want := `- [conflict] components are incompatible via a declared conflict (component "a" vs "b") token "git"`
	if got != want {
		t.Fatalf("formatted output mismatch:\n got: %s\nwant: %s", got, want)
	}
}

// TestIncompatibleErrorDetectable: the returned error is an *IncompatibleError
// and matches the ErrIncompatible sentinel via errors.Is.
func TestIncompatibleErrorDetectable(t *testing.T) {
	a := comp("a", func(x *Component) { x.Conflicts = []string{TokenGit} })
	b := comp("b", func(x *Component) { x.Provides = []string{TokenGit} })
	_, ie := Validate(Input{Selected: []Component{a, b}})
	if ie == nil {
		t.Fatalf("expected incompatible error")
	}
	if !errors.Is(ie, ErrIncompatible) {
		t.Fatalf("expected errors.Is(ie, ErrIncompatible) to be true")
	}
	var as *IncompatibleError
	if !errors.As(ie, &as) {
		t.Fatalf("expected errors.As to *IncompatibleError")
	}
	if as.Report == nil {
		t.Fatalf("expected report on incompatible error")
	}
}

// TestValidReportsNilError: a valid input returns a nil error, distinguishing a
// clean configuration from any failure.
func TestValidReportsNilError(t *testing.T) {
	c := comp(TokenTerminal, func(x *Component) { x.Provides = []string{TokenTerminal} })
	rep, err := Validate(Input{Selected: []Component{c}})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !rep.Valid {
		t.Fatalf("expected valid report")
	}
}

// TestGenericErrorsRemainDistinguishable: the compatibility failure type must
// not claim generic internal errors. This documents that any error not being an
// *IncompatibleError is not a compatibility failure.
func TestGenericErrorsRemainDistinguishable(t *testing.T) {
	generic := errors.New("some internal error")
	if errors.Is(generic, ErrIncompatible) {
		t.Fatalf("generic error must not match ErrIncompatible")
	}
	var ie *IncompatibleError
	if errors.As(generic, &ie) {
		t.Fatalf("generic error must not be an *IncompatibleError")
	}
}

// TestIssueCodesStable: codes are part of the public contract and must be
// stable strings, not empty.
func TestIssueCodesStable(t *testing.T) {
	want := []Code{
		CodeDuplicateSelection,
		CodeUnknownToken,
		CodeSelfConflict,
		CodeConflict,
		CodeUnsatisfiedRequirement,
		CodeSlotCollision,
	}
	seen := map[Code]bool{}
	for _, c := range want {
		if c == "" {
			t.Fatalf("issue code must not be empty")
		}
		if seen[c] {
			t.Fatalf("duplicate issue code %q", c)
		}
		seen[c] = true
	}
}

func TestDuplicateSelectionDetected(t *testing.T) {
	c := comp(TokenTerminal, func(x *Component) { x.Provides = []string{TokenTerminal} })
	rep, ie := Validate(Input{Selected: []Component{c, c}})
	if ie == nil {
		t.Fatalf("expected duplicate-selection error")
	}
	if !hasIssue(rep, CodeDuplicateSelection) {
		t.Fatalf("expected duplicate-selection issue, got %v", rep.Issues)
	}
}

// TestZeroChangeBoundary: Validate must not write state, invoke external
// commands, or mutate its input. Run inside an isolated temp dir and assert the
// directory is unchanged afterward.
func TestZeroChangeBoundary(t *testing.T) {
	dir := t.TempDir()
	before, err := snapshotDir(dir)
	if err != nil {
		t.Fatalf("snapshot before: %v", err)
	}

	orig := comp("orig", func(x *Component) {
		x.Provides = []string{TokenTerminal, TokenTerminal}
		x.Requires = []string{TokenTerminal}
		x.Slots = map[string]string{"compositor": "niri"}
	})
	kept := comp("orig", func(x *Component) {
		x.Provides = []string{TokenTerminal, TokenTerminal}
		x.Requires = []string{TokenTerminal}
		x.Slots = map[string]string{"compositor": "niri"}
	})

	// Run many validations including invalid ones inside the temp dir.
	cwd, _ := os.Getwd()
	_ = os.Chdir(dir)
	for i := 0; i < 10; i++ {
		Validate(Input{Selected: []Component{orig}, Installed: []Component{
			{Name: "other", Kind: KindEnvironment, Provides: []string{TokenGit}, Conflicts: []string{TokenTerminal}, Slots: map[string]string{"compositor": "labwc"}},
		}})
	}
	_ = os.Chdir(cwd)

	after, err := snapshotDir(dir)
	if err != nil {
		t.Fatalf("snapshot after: %v", err)
	}
	if len(after) != len(before) {
		t.Fatalf("validation created/changed files: before %v after %v", len(before), len(after))
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			t.Fatalf("validation removed a file %q", path)
		}
	}

	// Input components must not be mutated (tokens stayed sorted/de-duped).
	if len(orig.Provides) != 2 || orig.Provides[0] != TokenTerminal {
		t.Fatalf("validation mutated input Provides: %v", orig.Provides)
	}
	if orig.Slots["compositor"] != "niri" {
		t.Fatalf("validation mutated input Slots: %v", orig.Slots)
	}
	if len(kept.Slots) != 1 {
		t.Fatalf("validation leaked into unrelated copy")
	}
}

func snapshotDir(dir string) (map[string]os.FileInfo, error) {
	out := map[string]os.FileInfo{}
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		out[path] = info
		return nil
	})
	return out, err
}
