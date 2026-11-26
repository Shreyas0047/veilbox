package plan

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Shreyas0047/veilbox/v3/internal/catalog"
	"github.com/Shreyas0047/veilbox/v3/internal/compat"
	"github.com/Shreyas0047/veilbox/v3/internal/domain"
)

// fixtureCatalog writes a small, self-consistent catalog and returns it.
func fixtureCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"profiles/developer.yaml": `schema_version: 1
kind: profile
metadata:
  name: developer
  display_name: Developer
spec:
  recommended_capabilities:
    - terminal
  optional_capabilities: []
`,
		"capabilities/terminal.yaml": `schema_version: 1
kind: capability
metadata:
  name: terminal
  display_name: Terminal
  domain: Core
  tier: implemented
spec:
  provides:
    - terminal
  rpm_payload: true
  packages:
    - foot
`,
		"capabilities/editor.yaml": `schema_version: 1
kind: capability
metadata:
  name: editor
  display_name: Editor
  domain: Core
  tier: implemented
spec:
  provides:
    - editor
  rpm_payload: true
  packages:
    - neovim
`,
		"capabilities/cloud.yaml": `schema_version: 1
kind: capability
metadata:
  name: cloud
  display_name: Cloud
  domain: Cloud
  tier: planned
spec:
  provides:
    - cloud
  rpm_payload: false
`,
		"environments/niri-desktop.yaml": `schema_version: 1
kind: environment
metadata:
  name: niri-desktop
  display_name: Niri
spec:
  compositor: niri
  shell: noctalia
  session_file: niri.desktop
  rpm_name: veilbox-experience-niri-desktop
  packages:
    - veilbox-experience-niri-desktop
  provides:
    - desktop-environment
    - compositor-wayland
    - tiling-compositor
  requires:
    - terminal
`,
	}
	writeFiles(t, root, files)
	c, err := catalog.Load(root)
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return c
}

func newBuilder(c *catalog.Catalog, installed []string, active string) *Builder {
	return &Builder{
		Catalog:      c,
		InitialState: &domain.State{InstalledEnvironments: installed, ActiveEnvironment: active},
		Now:          func() time.Time { return time.Unix(0, 0) },
	}
}

func TestBuildInstallValidProducesPlan(t *testing.T) {
	c := fixtureCatalog(t)
	b := newBuilder(c, nil, "")

	pl, err := b.BuildInstall("niri-desktop", []string{"terminal", "editor"})
	if err != nil {
		t.Fatalf("expected valid plan, got error: %v", err)
	}
	if pl.Phase != PhaseInstall {
		t.Errorf("phase = %q, want %q", pl.Phase, PhaseInstall)
	}
	if !pl.Compat.Valid {
		t.Errorf("expected valid compat, got %+v", pl.Compat)
	}
	// D4: packages sourced from explicit lists (env + implemented capabilities).
	want := []string{"foot", "neovim", "veilbox-experience-niri-desktop"}
	if got := packageNames(pl); !equalStr(got, want) {
		t.Errorf("packages = %v, want %v", got, want)
	}
}

func TestBuildInstallPlannedCapabilityNoPackage(t *testing.T) {
	c := fixtureCatalog(t)
	b := newBuilder(c, nil, "")
	// terminal satisfies niri-desktop's requires; cloud is planned (no package).
	pl, err := b.BuildInstall("niri-desktop", []string{"terminal", "cloud"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, p := range pl.Packages {
		if p.Name == "cloud" {
			t.Errorf("planned capability must not contribute packages, got %v", p)
		}
	}
	want := []string{"foot", "veilbox-experience-niri-desktop"}
	if got := packageNames(pl); !equalStr(got, want) {
		t.Errorf("packages = %v, want %v", got, want)
	}
}

func TestBuildInstallIncompatibleReturnsNoPlan(t *testing.T) {
	// An environment requiring `editor` when no capability provides it is
	// genuinely incompatible (registered token, unsatisfied requirement).
	root := t.TempDir()
	files := map[string]string{
		"environments/env.yaml": `schema_version: 1
kind: environment
metadata:
  name: env
  display_name: Env
spec:
  compositor: niri
  shell: noctalia
  packages:
    - pkg-a
  provides:
    - desktop-environment
  requires:
    - editor
`,
	}
	writeFiles(t, root, files)
	// Empty profiles and capabilities dirs are required by the loader.
	writeFiles(t, root, map[string]string{
		"profiles/.keep":     "",
		"capabilities/.keep": "",
	})
	c, err := catalog.Load(root)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	b := newBuilder(c, nil, "")
	pl, err := b.BuildInstall("env", nil)
	if err == nil {
		t.Fatalf("expected error for unsatisfied requirement; got plan %+v", pl)
	}
	if pl != nil {
		t.Error("must not return a plan on incompatible selection")
	}
	var ie *compat.IncompatibleError
	if !errors.As(err, &ie) {
		t.Errorf("expected *compat.IncompatibleError, got %T", err)
	}
	if !errors.Is(err, compat.ErrIncompatible) {
		t.Error("error must match compat.ErrIncompatible")
	}
}

func TestBuildInstallDeterministic(t *testing.T) {
	c := fixtureCatalog(t)
	b1 := newBuilder(c, nil, "")
	b2 := newBuilder(c, nil, "")

	p1, err := b1.BuildInstall("niri-desktop", []string{"editor", "terminal"})
	if err != nil {
		t.Fatal(err)
	}
	p2, err := b2.BuildInstall("niri-desktop", []string{"terminal", "editor"})
	if err != nil {
		t.Fatal(err)
	}
	// Deterministic: same selection in different order must produce identical
	// packages (sorted), same context, same phase.
	if len(p1.Packages) != len(p2.Packages) {
		t.Fatalf("package count differs: %d vs %d", len(p1.Packages), len(p2.Packages))
	}
	for i := range p1.Packages {
		if p1.Packages[i].Name != p2.Packages[i].Name {
			t.Errorf("package order differs at %d: %v vs %v", i, p1.Packages[i].Name, p2.Packages[i].Name)
		}
	}
	b1e, _ := Encode(p1)
	b2e, _ := Encode(p2)
	if string(b1e) != string(b2e) {
		t.Errorf("encoded plans differ for equivalent selections:\n%s\n%s", b1e, b2e)
	}
}

func TestBuildInstallContextFromState(t *testing.T) {
	c := fixtureCatalog(t)
	b := newBuilder(c, []string{"labwc-minimal"}, "labwc-minimal")
	pl, err := b.BuildInstall("niri-desktop", []string{"terminal"})
	if err != nil {
		t.Fatal(err)
	}
	if pl.Context.Active != "labwc-minimal" {
		t.Errorf("active = %q, want labwc-minimal", pl.Context.Active)
	}
}

func TestBuildInstallUnknownEnvironment(t *testing.T) {
	c := fixtureCatalog(t)
	b := newBuilder(c, nil, "")
	if _, err := b.BuildInstall("ghost", nil); err == nil {
		t.Fatal("expected error for unknown environment")
	}
}

func TestBuildInstallUnknownCapability(t *testing.T) {
	c := fixtureCatalog(t)
	b := newBuilder(c, nil, "")
	if _, err := b.BuildInstall("niri-desktop", []string{"ghost"}); err == nil {
		t.Fatal("expected error for unknown capability")
	}
}

func TestPlanJSONSerializable(t *testing.T) {
	c := fixtureCatalog(t)
	b := newBuilder(c, nil, "")
	pl, err := b.BuildInstall("niri-desktop", []string{"terminal"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := Encode(pl)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	s := string(data)
	for _, want := range []string{`"phase"`, `"packages"`, `"niri-desktop"`} {
		if !strings.Contains(s, want) {
			t.Errorf("encoded JSON missing %q:\n%s", want, s)
		}
	}
}

// --- test helpers ---

func packageNames(pl *PlanInstall) []string {
	out := make([]string, 0, len(pl.Packages))
	for _, p := range pl.Packages {
		out = append(out, p.Name)
	}
	return out
}

// writeFiles writes a set of relative-path -> content map under root.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
}

func equalStr(a, b []string) bool {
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
