// Package compat implements the generic, declarative compatibility engine for
// Veilbox v3.
//
// The engine validates that a set of selected and installed components can
// coexist, using only the normalized, declarative compatibility information
// carried by each component (provides/requires/conflicts/slots). It is fully
// generic: it never branches on component names, environment names, compositor
// names, or any other instance-specific value.
//
// Phase 1 is a pure, side-effect-free validation library. It performs no
// filesystem writes, spawns no external commands, and does not consult the
// live system. It is designed to be used as a mandatory preflight gate before
// any mutation (DNF, hooks, configuration, activation, state writes) in later
// phases.
//
// REBUILD DECISION: This package and its API surface are a Phase 1 rebuild
// design, NOT recovered historical implementation. Reused names (Validate,
// IncompatibleError, FormatIssues) are deliberate rebuild choices, documented
// as such, and carry no claim of recovered source compatibility.
package compat

// CompatKind identifies the class of a normalized component.
type CompatKind string

// KindEnvironment is a desktop environment component.
// KindCapability is a provisioning capability component.
const (
	KindEnvironment CompatKind = "environment"
	KindCapability  CompatKind = "capability"
)

// Component is the normalized, catalog-kind-agnostic representation the
// compatibility engine operates on. It carries only the information required
// for compatibility analysis.
//
// This is distinct from domain.Component (a lifecycle/plan unit in Phase 0).
// domain.Component is reserved for plan construction; compat.Component is the
// validation abstraction. Keeping them separate lets the compat package stay
// independent of the domain and catalog packages and of any lifecycle concerns.
type Component struct {
	// Name is the stable identity of the component (e.g. a capability or
	// environment name). The engine treats it as an opaque string.
	Name string
	// Kind identifies the component class. The engine uses it only for
	// diagnostics and deterministic ordering; it never alters behavior by kind.
	Kind CompatKind
	// Provides lists the tokens this component makes available to the set.
	Provides []string
	// Requires lists the tokens this component must have satisfied by the set.
	Requires []string
	// Conflicts lists tokens that, when provided by any OTHER component in the
	// set, make the pair incompatible. Declared on a single side; the engine
	// derives the symmetric incompatible pairs.
	Conflicts []string
	// Slots maps exclusive resource keys to the value occupying them. Two
	// distinct components occupying the same slot name are incompatible
	// regardless of slot value. Slot names form a namespace separate from
	// tokens.
	Slots map[string]string
	// Origin records the source of the component for diagnostics (e.g. a
	// catalog object path). Optional; used in issue messages only.
	Origin string
}

// Severity grades a compatibility issue.
type Severity string

// SeverityError marks an issue that makes the configuration incompatible.
const SeverityError Severity = "error"

// Code is a stable, machine-readable identifier for a class of compatibility
// issue. Codes are part of the public contract and must not change meaning.
type Code string

// Compatibility issue codes.
const (
	// CodeDuplicateSelection: the same component appears more than once in the
	// selected set.
	CodeDuplicateSelection Code = "duplicate-selection"
	// CodeUnknownToken: a manifest referenced a token not in the registry.
	CodeUnknownToken Code = "unknown-token"
	// CodeSelfConflict: a component's provides and conflicts overlap, an
	// internally inconsistent declaration. Detected at catalog/declaration
	// level; never produces a runtime self-conflict.
	CodeSelfConflict Code = "self-conflict"
	// CodeConflict: two distinct components are incompatible via a conflict
	// token provided by the other.
	CodeConflict Code = "conflict"
	// CodeUnsatisfiedRequirement: a required token is not provided by any
	// component in the effective set.
	CodeUnsatisfiedRequirement Code = "unsatisfied-requirement"
	// CodeSlotCollision: two distinct components occupy the same exclusive
	// slot name.
	CodeSlotCollision Code = "slot-collision"
)

// CompatibilityIssue is a single compatibility finding.
type CompatibilityIssue struct {
	Code      Code
	Severity  Severity
	Component string // owning component; "" if not component-scoped
	Other     string // second component (conflict pair / slot peer)
	Token     string // relevant token, if any
	Slot      string // relevant slot name, if any
	SlotValue string // relevant slot value, if any
	Message   string // human-readable detail
}

// CompatibilityReport aggregates the compatibility issues for one validation
// run. Valid is true only when there are no issues.
type CompatibilityReport struct {
	Valid  bool
	Issues []CompatibilityIssue
}

// Input is the generic, DNF-free, system-free context for one validation run.
//
// Selected are the components requested for installation. Installed are the
// components already present. Together they form the "effective set" against
// which provides/requires/conflicts/slots are evaluated.
//
// Validation never queries the live system: installed components must be
// supplied here as data/context (e.g. derived from state in a later phase).
//
// The registry used is the package-level central registry.
type Input struct {
	Selected  []Component
	Installed []Component
}
