// Package plan builds serializable, deterministic installation plans for
// Veilbox v3.
//
// A PlanInstall is generated ONLY after the compatibility preflight has
// produced a valid result. Generation is gated on compat.Validate returning
// Valid, so an incompatible selection never yields a plan and never mutates
// system state.
//
// REBUILD DECISION: The historical Plan/PlanInstall model is UNKNOWN. The
// types in this package are a deliberate Phase 2 rebuild design, documented as
// such, and carry no claim of recovered source compatibility.
package plan

import (
	"time"

	"github.com/Shreyas0047/veilbox/v3/internal/domain"
)

// Phase identifies the lifecycle operation a PlanInstall represents.
type Phase string

// Lifecycle phases a plan can represent.
const (
	PhaseInstall  Phase = "install"
	PhaseRemove   Phase = "remove"
	PhaseSwitch   Phase = "switch"
	PhaseActivate Phase = "activate"
)

// PackageType identifies the payload kind carried by a package requirement.
//
// Phase 2 supports only RPM payloads. A dnf transaction group would be an
// explicit future extension and is not introduced here.
type PackageType string

// PackageTypeRpm is an RPM package payload.
const PackageTypeRpm PackageType = "rpm"

// PackageAction is a single resolved package requirement sourced from the
// explicit `packages` lists in catalog manifests (the source of truth for
// resolution; never auto-derived in Phase 2).
type PackageAction struct {
	Name string
	Type PackageType
}

// HookPhase categorizes when a hook runs within the lifecycle.
type HookPhase string

// Hook phases supported by the Phase 2 hook model.
const (
	HookPreInstall   HookPhase = "pre-install"
	HookPostInstall  HookPhase = "post-install"
	HookPreActivate  HookPhase = "pre-activate"
	HookPostActivate HookPhase = "post-activate"
	// HookOnFailure is a compensating hook run when a later stage fails.
	HookOnFailure HookPhase = "on-failure"
)

// HookAction is one declarative hook invocation owned by a manifest/RPM.
type HookAction struct {
	// Phase is the lifecycle stage at which the hook runs.
	Phase HookPhase
	// Command is the external executable path (RPM-owned) to invoke.
	Command string
	// Args are static arguments to the command.
	Args []string
	// Timeout is the per-hook timeout; zero means the engine default.
	Timeout time.Duration
	// Environment is the declaring environment (for context/provenance);
	// empty for capability-owned hooks.
	Environment string
}

// ConfigAction is a generic configuration action applied by the lifecycle.
// The engine treats ConfigAction as opaque data and never branches on the
// environment name; environment-specific behavior lives in manifests/hooks.
type ConfigAction struct {
	// Type is a generic action class (e.g. install-file, render-template).
	Type string
	// Target is the filesystem path whose content is managed.
	Target string
	// Owner and Mode describe the resulting file ownership/perms.
	Owner string
	Mode  string
	// ContentSource is an environment-owned asset/template path.
	ContentSource string
	// Order provides a stable application ordering within the pipeline.
	Order int
	// Environment records provenance; not used for branching.
	Environment string
}

// ActivationAction records the (de)activation being planned.
type ActivationAction struct {
	// Environment is the environment being activated (or, for deactivate,
	// the environment being deactivated).
	Environment string
	// Deactivate is true when the action deactivates rather than activates.
	Deactivate bool
	// Timestamp is when activation is expected to be recorded; it is set by
	// the lifecycle only after success and never pre-claimed here.
	Timestamp string
}

// CompatSummary summarizes the preflight result embedded in a plan.
type CompatSummary struct {
	Valid   bool
	Issues  []string // human-readable issues; empty when Valid
	Methods []string // deterministic validation method summary (diagnostic)
}

// Selection captures the requested components for this plan.
type Selection struct {
	Environment  string
	Capabilities []string
	Profile      string
	// Remove marks a removal operation (Phase install/activate operate with
	// this set added; Phase remove operates with it removed).
	Remove bool
}

// Context is a snapshot of current state and catalog at plan time.
type Context struct {
	// Installed is the set of installed environments from state.
	Installed []string
	// Active is the currently active environment (may be empty).
	Active string
	// ActiveAt is the recorded activation timestamp (may be empty).
	ActiveAt string
}

// PlanInstall is a validated, serializable installation plan. It is produced
// only after a successful compatibility preflight and is deterministic
// (GeneratedAt is for audit only and never participates in plan identity).
type PlanInstall struct {
	Phase       Phase
	Selection   Selection
	Context     Context
	Compat      CompatSummary
	Packages    []PackageAction // resolved from explicit `packages` lists
	Hooks       []HookAction
	Config      []ConfigAction
	Activation  *ActivationAction
	GeneratedAt string // RFC3339 audit stamp; excluded from determinism
}

// State returns the underlying domain state snapshot embedded in Context.
func (p *PlanInstall) State() *domain.State {
	return &domain.State{
		ActiveEnvironment:      p.Context.Active,
		EnvironmentActivatedAt: p.Context.ActiveAt,
		InstalledEnvironments:  append([]string(nil), p.Context.Installed...),
	}
}
