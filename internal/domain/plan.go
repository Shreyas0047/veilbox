package domain

// PlanPhase enumerates the lifecycle phases a Plan may represent.
//
// Rebuild decision: the exact historical Plan schema is UNKNOWN. Phase 0 does
// not construct or execute plans; this type is reserved for the Phase 1+
// PlanInstall / lifecycle work.
type PlanPhase string

// Plan is the domain model for a validated, installable collection of
// components scheduled for application to the system.
//
// Intentionally minimal and unpopulated in Phase 0.
type Plan struct {
	Phase      PlanPhase
	Components []Component
}
