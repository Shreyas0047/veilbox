package catalog

import (
	"errors"
	"fmt"
	"sort"

	"github.com/Shreyas0047/veilbox/v3/internal/compat"
)

// ToComponents projects the catalog's capabilities and environments into
// normalized compatibility components. Profiles do not participate as
// compatibility components (they only select/recommend capabilities), so they
// are not projected here.
//
// The projection is purely data-driven: it copies the declarative
// provides/requires/conflicts/slots fields into compat.Component without any
// name- or kind-specific branching.
func (c *Catalog) ToComponents() []compat.Component {
	out := make([]compat.Component, 0, len(c.Capabilities)+len(c.Environments))

	// Deterministic order: sort names so the projection is stable.
	capNames := make([]string, 0, len(c.Capabilities))
	for n := range c.Capabilities {
		capNames = append(capNames, n)
	}
	sort.Strings(capNames)
	for _, n := range capNames {
		cap := c.Capabilities[n]
		out = append(out, compat.Component{
			Name:      cap.Name(),
			Kind:      compat.KindCapability,
			Provides:  append([]string(nil), cap.Spec.Provides...),
			Requires:  append([]string(nil), cap.Spec.Requires...),
			Conflicts: append([]string(nil), cap.Spec.Conflicts...),
			Origin:    fmt.Sprintf("%s/%s.yaml", "capabilities", cap.Name()),
		})
	}

	envNames := make([]string, 0, len(c.Environments))
	for n := range c.Environments {
		envNames = append(envNames, n)
	}
	sort.Strings(envNames)
	for _, n := range envNames {
		env := c.Environments[n]
		out = append(out, compat.Component{
			Name:      env.Name(),
			Kind:      compat.KindEnvironment,
			Provides:  append([]string(nil), env.Spec.Provides...),
			Requires:  append([]string(nil), env.Spec.Requires...),
			Conflicts: append([]string(nil), env.Spec.Conflicts...),
			Slots:     cloneStringMap(env.Spec.Slots),
			Origin:    fmt.Sprintf("%s/%s.yaml", "environments", env.Name()),
		})
	}

	return out
}

// ValidateCompat checks the catalog's compatibility declarations against the
// central token registry and validates slot declarations. It returns an error
// describing every declaration problem found.
//
// This is a structural declaration check (tokens registered, slots well-formed),
// NOT a full selection validation (which is compat.Validate). It runs during
// catalog load in Phase 1.
func (c *Catalog) ValidateCompat() error {
	comps := c.ToComponents()
	var errs []error
	for _, comp := range comps {
		for _, t := range comp.Provides {
			if !compat.KnownToken(t) {
				errs = append(errs, fmt.Errorf("%s: provides unknown token %q", comp.Origin, t))
			}
		}
		for _, t := range comp.Requires {
			if !compat.KnownToken(t) {
				errs = append(errs, fmt.Errorf("%s: requires unknown token %q", comp.Origin, t))
			}
		}
		for _, t := range comp.Conflicts {
			if !compat.KnownToken(t) {
				errs = append(errs, fmt.Errorf("%s: conflicts unknown token %q", comp.Origin, t))
			}
		}
	}
	// Provided tokens themselves must never be empty strings, and slots must
	// not contain empty slot names.
	for _, comp := range comps {
		for _, t := range comp.Provides {
			if t == "" {
				errs = append(errs, fmt.Errorf("%s: provides an empty token", comp.Origin))
			}
		}
		for k := range comp.Slots {
			if k == "" {
				errs = append(errs, fmt.Errorf("%s: declares an empty slot name", comp.Origin))
			}
		}
	}
	return errors.Join(errs...)
}

func cloneStringMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
