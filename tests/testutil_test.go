package tests_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// buildTestCatalog writes the full known Phase 0 catalog into a temp directory
// and returns its root. This isolates tests from the repo's committed catalog
// so tests do not depend on repository layout.
func buildTestCatalog(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, content string) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	profiles := map[string][]string{
		"cloud-engineer":    {"terminal", "git", "container", "cloud"},
		"developer":         {"terminal", "editor", "git", "container"},
		"devops":            {"terminal", "editor", "git", "container", "cloud"},
		"platform-engineer": {"terminal", "git", "container", "cloud"},
		"sre":               {"terminal", "git", "container", "cloud"},
	}
	for name, rec := range profiles {
		write("profiles/"+name+".yaml", fmt.Sprintf(`schema_version: 1
kind: profile
metadata:
  name: %s
  display_name: %s
spec:
  recommended_capabilities:%s
  optional_capabilities: []
  workspace_preferences:
    shell: bash
`, name, name, yamlList(rec)))
	}

	capabilities := map[string]struct {
		domain string
		tier   string
		pkg    string
	}{
		"terminal":  {"Core", "implemented", "foot"},
		"editor":    {"Core", "implemented", "neovim"},
		"git":       {"Core", "implemented", "git"},
		"container": {"Core", "implemented", "podman"},
		"cloud":     {"Cloud", "planned", ""},
	}
	for name, info := range capabilities {
		payload := "true"
		pkgLine := "\n  packages:\n    - " + info.pkg
		if name == "cloud" {
			payload = "false"
			pkgLine = ""
		}
		write("capabilities/"+name+".yaml", fmt.Sprintf(`schema_version: 1
kind: capability
metadata:
  name: %s
  display_name: %s
  domain: %s
  tier: %s
spec:
  provides:
    - %s
  rpm_payload: %s%s
`, name, name, info.domain, info.tier, name, payload, pkgLine))
	}

	envs := map[string][5]string{
		"niri-desktop":  {"niri", "noctalia", "niri.desktop", "veilbox-experience-niri-desktop", "veilbox-experience-niri-desktop"},
		"labwc-minimal": {"labwc", "labwc", "labwc.desktop", "veilbox-experience-labwc-minimal", "veilbox-experience-labwc-minimal"},
	}
	for name, info := range envs {
		write("environments/"+name+".yaml", fmt.Sprintf(`schema_version: 1
kind: environment
metadata:
  name: %s
  display_name: %s
  description: %s compositor
spec:
  compositor: %s
  shell: %s
  session_file: %s
  rpm_name: %s
  packages:
    - %s
  requires:
    - terminal
`, name, name, info[0], info[0], info[1], info[2], info[3], info[4]))
	}

	return root
}

func yamlList(items []string) string {
	if len(items) == 0 {
		return " []"
	}
	out := ""
	for _, i := range items {
		out += "\n    - " + i
	}
	return out
}

// runVeil runs the veil binary with the given env overrides and args.
func runVeil(t *testing.T, catalogDir, stateDir string, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(veilBin, args...)
	if catalogDir != "" {
		cmd.Env = append(os.Environ(), "VEILBOX_CATALOG_DIR="+catalogDir)
	} else {
		cmd.Env = os.Environ()
	}
	if stateDir != "" {
		cmd.Env = append(cmd.Env, "VEILBOX_STATE_DIR="+stateDir)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}
