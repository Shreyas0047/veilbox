package catalog

import (
	"os"
	"path/filepath"
	"testing"
)

// writeCatalogTree builds a temp catalog dir from a map of relativePath->content.
func writeCatalogTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return root
}

const validProfile = `schema_version: 1
kind: profile
metadata:
  name: developer
  display_name: Developer
spec:
  recommended_capabilities:
    - terminal
  optional_capabilities: []
`

const validCapability = `schema_version: 1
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
`

const validEnvironment = `schema_version: 1
kind: environment
metadata:
  name: niri-desktop
  display_name: Niri
spec:
  compositor: niri
  shell: noctalia
  packages:
    - veilbox-experience-niri-desktop
`

func TestLoadValidCatalog(t *testing.T) {
	root := writeCatalogTree(t, map[string]string{
		"profiles/developer.yaml":        validProfile,
		"capabilities/terminal.yaml":     validCapability,
		"environments/niri-desktop.yaml": validEnvironment,
	})
	c, err := Load(root)
	if err != nil {
		t.Fatalf("expected valid catalog, got: %v", err)
	}
	if len(c.Profiles) != 1 || len(c.Capabilities) != 1 || len(c.Environments) != 1 {
		t.Fatalf("unexpected counts: p=%d c=%d e=%d", len(c.Profiles), len(c.Capabilities), len(c.Environments))
	}
}

func TestLoadMissingDirectory(t *testing.T) {
	root := t.TempDir() // empty
	if _, err := Load(root); err == nil {
		t.Fatal("expected error for missing profiles directory")
	}
}

func TestLoadMalformedYAML(t *testing.T) {
	root := writeCatalogTree(t, map[string]string{
		"profiles/bad.yaml": "schema_version: [unclosed\nkind: profile\n",
	})
	if _, err := Load(root); err == nil {
		t.Fatal("expected error for malformed YAML")
	}
}

func TestLoadDuplicateName(t *testing.T) {
	root := writeCatalogTree(t, map[string]string{
		"capabilities/a.yaml": validCapability,
		"capabilities/b.yaml": func() string {
			// same name, different path
			return validCapability
		}(),
	})
	if _, err := Load(root); err == nil {
		t.Fatal("expected error for duplicate capability name")
	}
}

func TestLoadInvalidKind(t *testing.T) {
	root := writeCatalogTree(t, map[string]string{
		"profiles/x.yaml": `schema_version: 1
kind: capability
metadata:
  name: x
  display_name: X
spec: {}
`,
	})
	if _, err := Load(root); err == nil {
		t.Fatal("expected error for kind mismatch in profiles dir")
	}
}

func TestLoadInvalidCrossReference(t *testing.T) {
	root := writeCatalogTree(t, map[string]string{
		"profiles/developer.yaml": `schema_version: 1
kind: profile
metadata:
  name: developer
  display_name: Developer
spec:
  recommended_capabilities:
    - does-not-exist
  optional_capabilities: []
`,
		"capabilities/terminal.yaml": validCapability,
	})
	if _, err := Load(root); err == nil {
		t.Fatal("expected error for unknown capability reference")
	}
}

func TestLoadUnsupportedSchemaVersion(t *testing.T) {
	root := writeCatalogTree(t, map[string]string{
		"capabilities/terminal.yaml": `schema_version: 99
kind: capability
metadata:
  name: terminal
  display_name: Terminal
  tier: implemented
spec: {}
`,
	})
	if _, err := Load(root); err == nil {
		t.Fatal("expected error for unsupported schema version")
	}
}

func TestLoadUnknownObjectAlone(t *testing.T) {
	// A stray file in the root (not under a kind subdir) is ignored.
	root := writeCatalogTree(t, map[string]string{
		"stray.yaml": "schema_version: 1\nkind: profile\n",
	})
	if _, err := Load(root); err == nil {
		t.Fatal("expected error because no kind subdirectories exist")
	}
}
