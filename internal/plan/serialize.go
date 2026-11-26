package plan

import "encoding/json"

// MarshalJSON serializes a plan deterministically (all map/slice fields are
// already sorted; GeneratedAt is included for audit but is not part of plan
// identity).
func (p *PlanInstall) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Phase       Phase             `json:"phase"`
		Selection   Selection         `json:"selection"`
		Context     Context           `json:"context"`
		Compat      CompatSummary     `json:"compat"`
		Packages    []PackageAction   `json:"packages"`
		Hooks       []HookAction      `json:"hooks"`
		Config      []ConfigAction    `json:"config"`
		Activation  *ActivationAction `json:"activation,omitempty"`
		GeneratedAt string            `json:"generated_at"`
	}{
		Phase:       p.Phase,
		Selection:   p.Selection,
		Context:     p.Context,
		Compat:      p.Compat,
		Packages:    p.Packages,
		Hooks:       p.Hooks,
		Config:      p.Config,
		Activation:  p.Activation,
		GeneratedAt: p.GeneratedAt,
	})
}

// Encode returns the JSON bytes of the plan (for --dry-run / --json output).
func Encode(p *PlanInstall) ([]byte, error) {
	return json.MarshalIndent(p, "", "  ")
}
