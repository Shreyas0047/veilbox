package plan

import (
	"sort"

	"github.com/Shreyas0047/veilbox/v3/internal/catalog"
	"github.com/Shreyas0047/veilbox/v3/internal/compat"
)

// projectEnvironment projects a catalog environment into a compat component.
// This mirrors catalog.ToComponents for single-object use (same data, no
// environment-name branching).
func projectEnvironment(env *catalog.Environment) compat.Component {
	return compat.Component{
		Name:      env.Name(),
		Kind:      compat.KindEnvironment,
		Provides:  append([]string(nil), env.Spec.Provides...),
		Requires:  append([]string(nil), env.Spec.Requires...),
		Conflicts: append([]string(nil), env.Spec.Conflicts...),
		Slots:     cloneMap(env.Spec.Slots),
		Origin:    "environment/" + env.Name(),
	}
}

// projectCapability projects a catalog capability into a compat component.
func projectCapability(cap *catalog.Capability) compat.Component {
	return compat.Component{
		Name:      cap.Name(),
		Kind:      compat.KindCapability,
		Provides:  append([]string(nil), cap.Spec.Provides...),
		Requires:  append([]string(nil), cap.Spec.Requires...),
		Conflicts: append([]string(nil), cap.Spec.Conflicts...),
		Origin:    "capability/" + cap.Name(),
	}
}

// normalizeNames de-duplicates and sorts a name slice deterministically.
func normalizeNames(names []string) []string {
	set := make(map[string]bool, len(names))
	for _, n := range names {
		if n != "" {
			set[n] = true
		}
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func cloneMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
