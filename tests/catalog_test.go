package tests_test

import (
	"os"
	"testing"

	"github.com/Shreyas0047/veilbox/v3/internal/catalog"
)

// TestCatalogAllObjectsLoaded verifies the committed Phase 0 catalog contains
// exactly the locked objects: 5 profiles, 5 capabilities, 2 environments.
func TestCatalogAllObjectsLoaded(t *testing.T) {
	c := loadCommittedCatalog(t)

	if len(c.Profiles) != 6 {
		t.Fatalf("expected 6 profiles, got %d", len(c.Profiles))
	}
	for _, name := range []string{"vibe-coder", "cloud-engineer", "developer", "devops", "platform-engineer", "sre"} {
		if _, ok := c.Profiles[name]; !ok {
			t.Errorf("missing profile %q", name)
		}
	}

	if len(c.Capabilities) != 12 {
		t.Fatalf("expected 12 capabilities, got %d", len(c.Capabilities))
	}
	for _, name := range []string{"terminal", "editor", "git", "container", "cloud", "kubernetes", "iac", "observability", "networking", "security", "runtimes", "ai"} {
		if _, ok := c.Capabilities[name]; !ok {
			t.Errorf("missing capability %q", name)
		}
	}

	if len(c.Environments) != 2 {
		t.Fatalf("expected 2 environments, got %d", len(c.Environments))
	}
	for _, name := range []string{"niri-desktop", "labwc-minimal"} {
		if _, ok := c.Environments[name]; !ok {
			t.Errorf("missing environment %q", name)
		}
	}
}

// TestCatalogCloudImplemented verifies cloud is implemented and has RPM payloads.
func TestCatalogCloudImplemented(t *testing.T) {
	c := loadCommittedCatalog(t)
	cloud := c.Capabilities["cloud"]
	if cloud == nil {
		t.Fatal("missing cloud capability")
	}
	if cloud.IsPlanned() {
		t.Error("cloud must be tier=implemented")
	}
	if !cloud.Spec.RpmPayload {
		t.Error("cloud must have rpm_payload=true")
	}
}

func loadCommittedCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.Load(committedCatalogDir(t))
	if err != nil {
		t.Fatalf("load committed catalog: %v", err)
	}
	return c
}

// committedCatalogDir returns the repo's committed catalog directory, relative
// to this test package (tests run with CWD set to the package directory).
func committedCatalogDir(t *testing.T) string {
	t.Helper()
	if _, err := os.Stat("../catalog"); err != nil {
		t.Fatalf("committed catalog not found: %v", err)
	}
	return "../catalog"
}
