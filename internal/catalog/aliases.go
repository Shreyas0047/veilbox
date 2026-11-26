package catalog

import "github.com/Shreyas0047/veilbox/v3/internal/domain"

// Package-level aliases so callers can use catalog.Profile etc. without
// importing the domain package directly.
type (
	Profile     = domain.Profile
	Capability  = domain.Capability
	Environment = domain.Environment
)
