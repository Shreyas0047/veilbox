// Package catalog loads and validates the declarative Veilbox v3 catalog.
//
// The catalog is stored as YAML under a configurable directory. Each object
// uses the shared envelope:
//
//	schema_version: 1
//	kind: <profile|capability|environment>
//	metadata: { ... }
//	spec:     { ... }
//
// Phase 0 performs basic structural validation. Phase 1 additionally validates
// compatibility declarations (token registry membership, slot well-formedness)
// at load time via ValidateCompat. Full selection compatibility semantics are
// evaluated by the internal/compat engine and are NOT part of catalog load.
package catalog

import "errors"

// Sub-directory names within the catalog root.
const (
	dirProfiles     = "profiles"
	dirCapabilities = "capabilities"
	dirEnvironments = "environments"
)

// Catalog is a validated, in-memory registry of catalog objects.
type Catalog struct {
	Profiles     map[string]*Profile
	Capabilities map[string]*Capability
	Environments map[string]*Environment
}

// Load reads the catalog from the given catalog root directory, then validates
// it. The catalog root must contain profiles/, capabilities/, and
// environments/ subdirectories.
func Load(root string) (*Catalog, error) {
	c := &Catalog{
		Profiles:     map[string]*Profile{},
		Capabilities: map[string]*Capability{},
		Environments: map[string]*Environment{},
	}

	var errs []error
	loadProfiles(c, root, &errs)
	loadCapabilities(c, root, &errs)
	loadEnvironments(c, root, &errs)

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	if err := c.validateCrossReferences(); err != nil {
		return nil, err
	}
	if err := c.ValidateCompat(); err != nil {
		return nil, err
	}
	return c, nil
}
