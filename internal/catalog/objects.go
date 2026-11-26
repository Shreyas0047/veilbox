package catalog

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/Shreyas0047/veilbox/v3/internal/domain"
	"gopkg.in/yaml.v3"
)

func loadProfiles(c *Catalog, root string, errs *[]error) {
	dir := filepath.Join(root, dirProfiles)
	collect := func(name string, data []byte) error {
		path := filepath.Join(dir, name)
		env, err := decodeEnvelope(data)
		if err != nil {
			return fmt.Errorf("%s: malformed YAML: %w", path, err)
		}
		if env.Kind != domain.KindProfile {
			return fmt.Errorf("%s: expected kind %q, got %q", path, domain.KindProfile, env.Kind)
		}
		if err := checkSchemaVersion(path, env.Kind, env.SchemaVersion); err != nil {
			return err
		}
		var p Profile
		if err := yaml.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("%s: malformed YAML: %w", path, err)
		}
		if err := p.Validate(); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if _, ok := c.Profiles[p.Metadata.Name]; ok {
			return fmt.Errorf("%s: duplicate profile name %q", path, p.Metadata.Name)
		}
		c.Profiles[p.Metadata.Name] = &p
		return nil
	}
	if err := readYAMLFiles(dir, collect); err != nil {
		*errs = append(*errs, err)
	}
}

func loadCapabilities(c *Catalog, root string, errs *[]error) {
	dir := filepath.Join(root, dirCapabilities)
	collect := func(name string, data []byte) error {
		path := filepath.Join(dir, name)
		env, err := decodeEnvelope(data)
		if err != nil {
			return fmt.Errorf("%s: malformed YAML: %w", path, err)
		}
		if env.Kind != domain.KindCapability {
			return fmt.Errorf("%s: expected kind %q, got %q", path, domain.KindCapability, env.Kind)
		}
		if err := checkSchemaVersion(path, env.Kind, env.SchemaVersion); err != nil {
			return err
		}
		var cap Capability
		if err := yaml.Unmarshal(data, &cap); err != nil {
			return fmt.Errorf("%s: malformed YAML: %w", path, err)
		}
		if err := cap.Validate(); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if _, ok := c.Capabilities[cap.Metadata.Name]; ok {
			return fmt.Errorf("%s: duplicate capability name %q", path, cap.Metadata.Name)
		}
		c.Capabilities[cap.Metadata.Name] = &cap
		return nil
	}
	if err := readYAMLFiles(dir, collect); err != nil {
		*errs = append(*errs, err)
	}
}

func loadEnvironments(c *Catalog, root string, errs *[]error) {
	dir := filepath.Join(root, dirEnvironments)
	collect := func(name string, data []byte) error {
		path := filepath.Join(dir, name)
		env, err := decodeEnvelope(data)
		if err != nil {
			return fmt.Errorf("%s: malformed YAML: %w", path, err)
		}
		if env.Kind != domain.KindEnvironment {
			return fmt.Errorf("%s: expected kind %q, got %q", path, domain.KindEnvironment, env.Kind)
		}
		if err := checkSchemaVersion(path, env.Kind, env.SchemaVersion); err != nil {
			return err
		}
		var e Environment
		if err := yaml.Unmarshal(data, &e); err != nil {
			return fmt.Errorf("%s: malformed YAML: %w", path, err)
		}
		if err := e.Validate(); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if _, ok := c.Environments[e.Metadata.Name]; ok {
			return fmt.Errorf("%s: duplicate environment name %q", path, e.Metadata.Name)
		}
		c.Environments[e.Metadata.Name] = &e
		return nil
	}
	if err := readYAMLFiles(dir, collect); err != nil {
		*errs = append(*errs, err)
	}
}

// validateCrossReferences checks that capability references made by profiles
// resolve to capabilities present in the catalog.
func (c *Catalog) validateCrossReferences() error {
	var errs []error
	for name, p := range c.Profiles {
		refs := append([]string{}, p.Spec.RecommendedCapabilities...)
		refs = append(refs, p.Spec.OptionalCapabilities...)
		for _, ref := range refs {
			if _, ok := c.Capabilities[ref]; !ok {
				errs = append(errs, fmt.Errorf("profile %q references unknown capability %q", name, ref))
			}
		}
	}
	return errors.Join(errs...)
}
