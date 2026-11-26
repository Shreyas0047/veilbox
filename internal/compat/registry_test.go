package compat

import (
	"sort"
	"testing"
)

func TestKnownToken(t *testing.T) {
	if !KnownToken(TokenTerminal) {
		t.Fatalf("expected %q to be a known token", TokenTerminal)
	}
	if !KnownToken(TokenCloud) {
		t.Fatalf("expected %q to be a known token", TokenCloud)
	}
	if !KnownToken(TokenCompositorWayland) {
		t.Fatalf("expected %q to be a known token", TokenCompositorWayland)
	}
	if KnownToken("definitely-not-a-real-token") {
		t.Fatalf("expected unknown token to be rejected")
	}
	if KnownToken("") {
		t.Fatalf("expected empty string to be rejected")
	}
}

func TestTokenCategoryOf(t *testing.T) {
	cat, ok := TokenCategoryOf(TokenEditor)
	if !ok {
		t.Fatalf("expected %q to be registered", TokenEditor)
	}
	if cat != CategoryCapability {
		t.Fatalf("expected capability category, got %q", cat)
	}
	if _, ok := TokenCategoryOf("bogus"); ok {
		t.Fatalf("expected bogus token to be unknown")
	}
}

func TestTokensDeterministic(t *testing.T) {
	// The registry must be deterministic and contain no duplicates.
	a := Tokens()
	b := Tokens()
	if len(a) != len(b) {
		t.Fatalf("token list length changed between calls")
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("token list order not stable: %v vs %v", a, b)
		}
	}
	if !sort.StringsAreSorted(a) {
		t.Fatalf("token list not sorted: %v", a)
	}

	all := map[string]bool{}
	for _, tok := range a {
		if all[tok] {
			t.Fatalf("duplicate token %q", tok)
		}
		all[tok] = true
		if !KnownToken(tok) {
			t.Fatalf("Tokens() returned unregistered token %q", tok)
		}
	}
}

func TestTokensByCategoryCoverage(t *testing.T) {
	byCat := TokensByCategory()
	var gathered []string
	for _, toks := range byCat {
		for _, tok := range toks {
			gathered = append(gathered, tok)
		}
	}
	sort.Strings(gathered)
	if len(gathered) != len(Tokens()) {
		t.Fatalf("grouped tokens do not cover registry: %d vs %d", len(gathered), len(Tokens()))
	}
	// Ensure every registry token appears exactly once in the grouped view.
	seen := map[string]int{}
	for _, tok := range gathered {
		seen[tok]++
	}
	for tok := range seen {
		if seen[tok] != 1 {
			t.Fatalf("token %q appears %d times in grouped view", tok, seen[tok])
		}
	}
}

// TestRegistryUnknownTokenRejectedAsDeclaration locks that a manifest declaring
// an unregistered token is rejected deterministically at validation time.
func TestRegistryUnknownTokenRejectedAsDeclaration(t *testing.T) {
	c := comp("t", func(x *Component) {
		x.Provides = []string{"totally-fake-token"}
	})
	rep, ie := Validate(Input{Selected: []Component{c}})
	if ie == nil {
		t.Fatalf("expected declaration error for unknown token")
	}
	n := 0
	for _, iss := range rep.Issues {
		if iss.Code == CodeUnknownToken && iss.Token == "totally-fake-token" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("expected exactly one unknown-token issue, got %d (%v)", n, rep.Issues)
	}
}

// TestRegistryContainsPhase1Vocabulary locks the Phase 1 rebuild-defined token
// set so any future change is deliberate.
func TestRegistryContainsPhase1Vocabulary(t *testing.T) {
	want := []string{
		TokenTerminal,
		TokenEditor,
		TokenGit,
		TokenContainer,
		TokenCloud,
		TokenDesktopEnvironment,
		TokenCompositorWayland,
		TokenTilingCompositor,
		TokenStackingCompositor,
		TokenNotificationDaemon,
		TokenLauncher,
	}
	for _, tok := range want {
		if !KnownToken(tok) {
			t.Errorf("Phase 1 vocabulary token %q missing from registry", tok)
		}
	}
}
