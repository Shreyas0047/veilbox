package tests_test

import (
	"testing"

	"github.com/Shreyas0047/veilbox/v3/internal/domain"
	"github.com/Shreyas0047/veilbox/v3/internal/state"
)

// TestStatePersistenceViaManager exercises save/load through the state manager
// against a temp directory. The exhaustive corruption/validation matrix lives
// in the co-located internal tests.
func TestStatePersistenceViaManager(t *testing.T) {
	mgr := state.NewManager(t.TempDir())
	s := &domain.State{
		SchemaVersion:         domain.StateSchemaVersion,
		ActiveEnvironment:     "niri-desktop",
		InstalledEnvironments: []string{"niri-desktop"},
	}
	if err := mgr.Save(s); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := mgr.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.ActiveEnvironment != "niri-desktop" {
		t.Fatalf("unexpected active environment %q", loaded.ActiveEnvironment)
	}
}

func TestStateDirDefaultIsSystemPath(t *testing.T) {
	t.Setenv(state.EnvStateDir, "")
	dir, err := state.ResolveDir("")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if dir != state.DefaultStateDir {
		t.Fatalf("expected default %q, got %q", state.DefaultStateDir, dir)
	}
}
