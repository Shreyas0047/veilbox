package domain

// ComponentKind enumerates the kinds of components represented in a Plan.
//
// Rebuild decision: the exact historical Component model is UNKNOWN. Phase 0
// defines only an empty placeholder type here so that later phases can
// introduce the full model without reshaping the public package surface.
type ComponentKind string

// Component is the domain model for a unit of provisioning (a capability or
// environment package selected for installation).
//
// Not populated in Phase 0; provided as a stable home for Phase 1+ lifecycle
// work.
type Component struct {
	Name string
	Kind ComponentKind
}
