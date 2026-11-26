package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Shreyas0047/veilbox/v3/internal/domain"
)

func TestLoadNotFound(t *testing.T) {
	mgr := NewManager(t.TempDir())
	if _, err := mgr.Load(); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}

func TestSaveAndReload(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir)
	s := &domain.State{
		SchemaVersion:         domain.StateSchemaVersion,
		ActiveEnvironment:     "niri-desktop",
		InstalledEnvironments: []string{"niri-desktop"},
	}
	if err := mgr.Save(s); err != nil {
		t.Fatalf("save: %v", err)
	}
	if !mgr.Exists() {
		t.Fatal("expected state file to exist")
	}
	loaded, err := mgr.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.ActiveEnvironment != "niri-desktop" {
		t.Fatalf("unexpected active environment %q", loaded.ActiveEnvironment)
	}
	if loaded.SchemaVersion != domain.StateSchemaVersion {
		t.Fatalf("unexpected schema version %d", loaded.SchemaVersion)
	}
}

func TestSaveEncodesNewlineTerminatedJSON(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir)
	if err := mgr.Save(domain.NewState()); err != nil {
		t.Fatalf("save: %v", err)
	}
	data, err := os.ReadFile(mgr.Path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !strings.HasSuffix(string(data), "\n") {
		t.Fatal("expected newline-terminated JSON")
	}
}

func TestAtomicReplace(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir)
	first := &domain.State{SchemaVersion: domain.StateSchemaVersion, Profile: "first"}
	second := &domain.State{SchemaVersion: domain.StateSchemaVersion, Profile: "second"}
	if err := mgr.Save(first); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := mgr.Save(second); err != nil {
		t.Fatalf("second save: %v", err)
	}
	// No temp files left behind.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".state-") {
			t.Fatalf("leftover temp file: %s", e.Name())
		}
	}
	loaded, err := mgr.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Profile != "second" {
		t.Fatalf("expected profile=second, got %q", loaded.Profile)
	}
}

func TestCorruptedJSON(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mgr.Path, []byte("{ not valid json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.Load(); err == nil {
		t.Fatal("expected error for corrupted JSON")
	}
}

func TestUnsupportedSchemaVersionOnLoad(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(mgr.Path, []byte("{\"schema_version\": 99}"), 0o644)
	if _, err := mgr.Load(); err == nil {
		t.Fatal("expected error for unsupported schema version")
	}
}

func TestInvalidActiveEnvironmentOnLoad(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(dir)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(mgr.Path, []byte(`{"schema_version":1,"active_environment":"nope","installed_environments":["niri-desktop"]}`), 0o644)
	if _, err := mgr.Load(); err == nil {
		t.Fatal("expected error for active env not installed")
	}
}

func TestSaveRefusesInvalidState(t *testing.T) {
	mgr := NewManager(t.TempDir())
	bad := &domain.State{SchemaVersion: domain.StateSchemaVersion, ActiveEnvironment: "x"}
	if err := mgr.Save(bad); err == nil {
		t.Fatal("expected error saving invalid state (active not installed)")
	}
}

func TestStatePathDerivation(t *testing.T) {
	mgr := NewManager("/tmp/foo")
	if mgr.Path != filepath.Join("/tmp/foo", StateFilename) {
		t.Fatalf("unexpected path %q", mgr.Path)
	}
}
