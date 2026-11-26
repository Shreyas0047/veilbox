package hooks

import (
	"github.com/Shreyas0047/veilbox/v3/internal/plan"
)

// ForPhase returns the hook actions for a given phase, in manifest order.
// Ordering is preserved as declared by the manifest; the engine does not
// invent its own ordering for hooks.
func ForPhase(hooks []plan.HookAction, phase plan.HookPhase) []plan.HookAction {
	var out []plan.HookAction
	for _, h := range hooks {
		if h.Phase == phase {
			out = append(out, h)
		}
	}
	return out
}
