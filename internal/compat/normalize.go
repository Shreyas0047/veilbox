package compat

import "sort"

// normalizedComponent is a component whose slice/map fields are made
// deterministic (sorted, de-duplicated) so validation output is stable across
// runs regardless of input order.
type normalizedComponent struct {
	Component
	provides  []string
	requires  []string
	conflicts []string
}

// shortNames returns the component Names of the given normalized components in
// input order (used for diagnostics and deterministic issue ordering).
func shortNames(cs []normalizedComponent) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.Name)
	}
	return out
}

// normalizeTokens sorts and de-duplicates a token slice.
func normalizeTokens(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(in))
	var out []string
	for _, t := range in {
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// normalize returns the deterministic normalized form of an input context. The
// effective set is the concatenation of selected and installed components.
//
// The returned normalized components are copies; the caller's Component values
// are never mutated (zero-change guarantee).
func normalize(in Input) (selected []normalizedComponent, installed []normalizedComponent) {
	selected = make([]normalizedComponent, 0, len(in.Selected))
	for _, c := range in.Selected {
		selected = append(selected, toNormalized(c))
	}
	installed = make([]normalizedComponent, 0, len(in.Installed))
	for _, c := range in.Installed {
		installed = append(installed, toNormalized(c))
	}
	return selected, installed
}

func toNormalized(c Component) normalizedComponent {
	slots := make(map[string]string, len(c.Slots))
	for k, v := range c.Slots {
		slots[k] = v
	}
	return normalizedComponent{
		Component: c,
		provides:  normalizeTokens(c.Provides),
		requires:  normalizeTokens(c.Requires),
		conflicts: normalizeTokens(c.Conflicts),
	}
}
