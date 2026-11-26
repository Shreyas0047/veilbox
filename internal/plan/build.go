package plan

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/Shreyas0047/veilbox/v3/internal/catalog"
	"github.com/Shreyas0047/veilbox/v3/internal/compat"
	"github.com/Shreyas0047/veilbox/v3/internal/domain"
)

// Builder constructs bulletproof plans.
type Builder struct {
	Catalog *catalog.Catalog
	// InitialState is the current authoritative state snapshot.
	InitialState *domain.State
	// DefaultHookTimeout bounds hook actions that declare no timeout.
	DefaultHookTimeout time.Duration
	// Now returns the current time; overridable for deterministic tests.
	Now func() time.Time
}

// NewBuilder returns a Builder with default clock and hook timeout.
func NewBuilder(cat *catalog.Catalog, st *domain.State) *Builder {
	return &Builder{
		Catalog:            cat,
		InitialState:       st,
		DefaultHookTimeout: 30 * time.Second,
		Now:                time.Now,
	}
}

// BuildInstall validates the requested selection and, only when the
// compatibility preflight passes, returns a PlanInstall. An incompatible or
// otherwise invalid selection returns an error and NO plan.
func (b *Builder) BuildInstall(envName string, caps []string) (*PlanInstall, error) {
	if b.Catalog == nil {
		return nil, errors.New("plan: catalog is nil")
	}
	env, ok := b.Catalog.Environments[envName]
	if !ok {
		return nil, fmt.Errorf("plan: unknown environment %q", envName)
	}

	// Resolve selected capability components.
	selectedCaps := []compat.Component{}
	capSet := make(map[string]bool)
	for _, cn := range normalizeNames(caps) {
		cap, ok := b.Catalog.Capabilities[cn]
		if !ok {
			return nil, fmt.Errorf("plan: unknown capability %q", cn)
		}
		if capSet[cn] {
			return nil, fmt.Errorf("plan: duplicate capability %q in selection", cn)
		}
		capSet[cn] = true
		selectedCaps = append(selectedCaps, projectCapability(cap))
	}

	// The selected environment plus selected capabilities form the selected set.
	selected := []compat.Component{projectEnvironment(env)}
	selected = append(selected, selectedCaps...)

	// Installed set comes from state (authoritative), projected via catalog.
	installed := b.installedComponents()

	// Mandatory preflight gate: plan generation only proceeds on a valid report.
	report, incompatErr := compat.Validate(compat.Input{Selected: selected, Installed: installed})
	if !report.Valid {
		if incompatErr != nil {
			return nil, fmt.Errorf("plan: %w", incompatErr)
		}
		return nil, fmt.Errorf("plan: %w", &compat.IncompatibleError{Report: report})
	}

	// Resolution is sourced strictly from explicit package lists.
	packages := b.resolvePackages(env, capSet)

	pl := &PlanInstall{
		Phase:       PhaseInstall,
		Selection:   Selection{Environment: envName, Capabilities: normalizeNames(caps)},
		Context:     planContext(b.InitialState),
		Compat:      CompatSummary{Valid: true},
		Packages:    packages,
		Hooks:       b.resolveEnvHooks(envName, env.Spec),
		Config:      b.resolveEnvConfig(envName, env.Spec),
		GeneratedAt: b.Now().UTC().Format(time.RFC3339),
	}
	pl.Compat.Methods = []string{"compat.Validate(selected ∪ installed)"}
	return pl, nil
}

// resolveEnvHooks converts the environment manifest's declared hooks into plan
// hook actions, preserving manifest order.
func (b *Builder) resolveEnvHooks(envName string, env domain.EnvironmentSpec) []HookAction {
	if len(env.Hooks) == 0 {
		return nil
	}
	out := make([]HookAction, 0, len(env.Hooks))
	for _, h := range env.Hooks {
		out = append(out, HookAction{
			Phase:       parseHookPhase(h.Phase),
			Command:     h.Command,
			Args:        append([]string(nil), h.Args...),
			Timeout:     parseDuration(h.Timeout, b.DefaultHookTimeout),
			Environment: envName,
		})
	}
	return out
}

// resolveEnvConfig converts the environment manifest's declared config actions
// into plan config actions, preserving manifest order.
func (b *Builder) resolveEnvConfig(envName string, env domain.EnvironmentSpec) []ConfigAction {
	if len(env.ConfigActions) == 0 {
		return nil
	}
	out := make([]ConfigAction, 0, len(env.ConfigActions))
	for i, a := range env.ConfigActions {
		order := a.Order
		if order == 0 {
			order = i + 1
		}
		out = append(out, ConfigAction{
			Type:          a.Type,
			Target:        a.Target,
			Owner:         a.Owner,
			Mode:          a.Mode,
			ContentSource: a.ContentSource,
			Order:         order,
			Environment:   envName,
		})
	}
	return out
}

// parseHookPhase maps a manifest phase string to the typed HookPhase constant.
// Unknown phases fall back to "on-failure" so plans degrade gracefully.
func parseHookPhase(raw string) HookPhase {
	switch HookPhase(raw) {
	case HookPreInstall, HookPostInstall, HookPreActivate, HookPostActivate, HookOnFailure:
		return HookPhase(raw)
	default:
		return HookOnFailure
	}
}

// parseDuration converts a Go duration string (e.g. "10s") to time.Duration,
// returning the provided default if empty or malformed.
func parseDuration(raw string, fallback time.Duration) time.Duration {
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return d
}

// installedComponents projects the installed environments from state into
// compat components. Only environments that exist in the catalog are included
// (unknown/legacy entries are ignored for compatibility purposes).
func (b *Builder) installedComponents() []compat.Component {
	var out []compat.Component
	if b.InitialState == nil {
		return out
	}
	names := append([]string(nil), b.InitialState.InstalledEnvironments...)
	sort.Strings(names)
	for _, n := range names {
		if env, ok := b.Catalog.Environments[n]; ok {
			out = append(out, projectEnvironment(env))
		}
	}
	return out
}

// resolvePackages merges the explicit package lists of the selected
// environment and each selected capability into a deterministic action list.
// It NEVER auto-derives package names from rpm_name (D4).
func (b *Builder) resolvePackages(env *catalog.Environment, capSet map[string]bool) []PackageAction {
	set := map[string]PackageAction{}
	add := func(name string) {
		if name != "" {
			set[name] = PackageAction{Name: name, Type: PackageTypeRpm}
		}
	}
	for _, n := range env.Spec.Packages {
		add(n)
	}
	names := make([]string, 0, len(capSet))
	for n := range capSet {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		cap := b.Catalog.Capabilities[n]
		if cap == nil || cap.IsPlanned() {
			continue // planned capabilities carry no payload (no packages)
		}
		for _, p := range cap.Spec.Packages {
			add(p)
		}
	}
	out := make([]PackageAction, 0, len(set))
	for _, a := range set {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// planContext snapshots the relevant state fields.
func planContext(st *domain.State) Context {
	if st == nil {
		return Context{}
	}
	return Context{
		Installed: append([]string(nil), st.InstalledEnvironments...),
		Active:    st.ActiveEnvironment,
		ActiveAt:  st.EnvironmentActivatedAt,
	}
}

// BuildRemove constructs a removal plan for an installed environment.
//
// The removal plan includes:
// - The environment's explicit packages (to be removed)
// - Hooks (pre-remove, post-remove phases would be added by environment manifest)
// - Deactivation if the environment is currently active
//
// The compatibility preflight ensures that removal does not break other installed
// environments' requirements. Shared dependencies (packages provided by other
// installed environments) are NOT removed — conservative cleanup policy.
func (b *Builder) BuildRemove(envName string) (*PlanInstall, error) {
	if b.Catalog == nil {
		return nil, NewPlanningFailureError("catalog is nil", nil)
	}
	env, ok := b.Catalog.Environments[envName]
	if !ok {
		return nil, NewUnknownCatalogItemError("environment", envName)
	}

	// Verify the environment is actually installed.
	if b.InitialState == nil || !isInstalled(b.InitialState, envName) {
		return nil, NewNotInstalledError(envName)
	}

	// Selected set for removal is just the environment being removed.
	selected := []compat.Component{projectEnvironment(env)}

	// Installed set includes ALL currently installed environments except the one being removed.
	// This ensures we check that removal doesn't break other installed environments.
	installed := b.installedComponentsExcept(envName)

	// Mandatory preflight gate: removal must not break other installed environments.
	report, incompatErr := compat.Validate(compat.Input{Selected: selected, Installed: installed})
	if !report.Valid {
		if incompatErr != nil {
			return nil, fmt.Errorf("plan: %w", incompatErr)
		}
		return nil, fmt.Errorf("plan: %w", &compat.IncompatibleError{Report: report})
	}

	// Resolution: packages from the environment being removed.
	// We do NOT remove capability packages here — capabilities are shared and
	// their packages remain until explicitly removed via a capability removal flow
	// (not yet implemented). This is the conservative shared-dependency policy.
	packages := b.resolvePackagesForRemoval(env)

	// Hooks for removal (pre-remove, post-remove would be added via manifest).
	// For now, we include environment hooks that might be relevant.
	hooks := b.resolveEnvHooksForRemoval(envName, env.Spec)

	// Activation action: deactivate if this environment is currently active.
	var activation *ActivationAction
	if b.InitialState != nil && b.InitialState.ActiveEnvironment == envName {
		activation = &ActivationAction{
			Environment: envName,
			Deactivate:  true,
		}
	}

	pl := &PlanInstall{
		Phase:       PhaseRemove,
		Selection:   Selection{Environment: envName, Remove: true},
		Context:     planContext(b.InitialState),
		Compat:      CompatSummary{Valid: true},
		Packages:    packages,
		Hooks:       hooks,
		Config:      nil, // Config actions not typically part of removal
		Activation:  activation,
		GeneratedAt: b.Now().UTC().Format(time.RFC3339),
	}
	pl.Compat.Methods = []string{"compat.Validate(selected ∪ installed)"}
	return pl, nil
}

// isInstalled checks if an environment name is in the installed list.
func isInstalled(st *domain.State, envName string) bool {
	if st == nil {
		return false
	}
	for _, e := range st.InstalledEnvironments {
		if e == envName {
			return true
		}
	}
	return false
}

// installedComponentsExcept returns all installed environments except the one
// being removed (for compatibility checking).
func (b *Builder) installedComponentsExcept(exclude string) []compat.Component {
	var out []compat.Component
	if b.InitialState == nil {
		return out
	}
	names := append([]string(nil), b.InitialState.InstalledEnvironments...)
	sort.Strings(names)
	for _, n := range names {
		if n == exclude {
			continue
		}
		if env, ok := b.Catalog.Environments[n]; ok {
			out = append(out, projectEnvironment(env))
		}
	}
	return out
}

// resolvePackagesForRemoval returns the explicit packages of the environment
// being removed. It does NOT include capability packages (conservative policy).
func (b *Builder) resolvePackagesForRemoval(env *catalog.Environment) []PackageAction {
	set := map[string]PackageAction{}
	for _, n := range env.Spec.Packages {
		if n != "" {
			set[n] = PackageAction{Name: n, Type: PackageTypeRpm}
		}
	}
	out := make([]PackageAction, 0, len(set))
	for _, a := range set {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// resolveEnvHooksForRemoval returns hooks relevant to removal (pre-remove,
// post-remove). For Phase 2, we return pre/post hooks that might be declared.
func (b *Builder) resolveEnvHooksForRemoval(envName string, env domain.EnvironmentSpec) []HookAction {
	var out []HookAction
	for _, h := range env.Hooks {
		phase := parseHookPhase(h.Phase)
		// Include hooks that could be relevant to removal
		if phase == HookPreInstall || phase == HookPostInstall ||
			phase == HookOnFailure {
			out = append(out, HookAction{
				Phase:       phase,
				Command:     h.Command,
				Args:        append([]string(nil), h.Args...),
				Timeout:     parseDuration(h.Timeout, b.DefaultHookTimeout),
				Environment: envName,
			})
		}
	}
	return out
}
