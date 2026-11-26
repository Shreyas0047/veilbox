package compat

import (
	"errors"
	"fmt"
	"strings"
)

// ErrIncompatible is a sentinel for matching compatibility failures with
// errors.Is(err, ErrIncompatible). Validate returns an *IncompatibleError whose
// Is method matches both this sentinel and other *IncompatibleError values.
var ErrIncompatible = errors.New("veilbox: compatibility validation failed")

// IncompatibleError signals that a configuration failed compatibility
// validation. It wraps the full CompatibilityReport so callers can inspect
// every issue.
//
// It is machine-detectable via errors.Is / errors.As:
//
//	errors.Is(err, compat.ErrIncompatible)   -> boolean compatibility check
//	var ie *compat.IncompatibleError
//	errors.As(err, &ie)                       -> full report access
//
// A compatibility failure is distinct from a generic internal error: the
// former is an *IncompatibleError (matching ErrIncompatible); any other error
// returned by the package is an internal error.
type IncompatibleError struct {
	Report *CompatibilityReport
}

// Error implements error using the deterministic formatted issue list.
func (e *IncompatibleError) Error() string {
	return FormatIssues(e.Report)
}

// Is allows errors.Is(e, ErrIncompatible) and errors.Is(e, other
// *IncompatibleError) to match.
func (e *IncompatibleError) Is(target error) bool {
	if target == ErrIncompatible {
		return true
	}
	_, ok := target.(*IncompatibleError)
	return ok
}

// FormatIssues renders a CompatibilityReport as deterministic, aligned,
// human-readable lines. An empty report renders as "<no issues>".
func FormatIssues(r *CompatibilityReport) string {
	if r == nil || len(r.Issues) == 0 {
		return "<no issues>"
	}
	var b strings.Builder
	for i, iss := range r.Issues {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "- [%s] %s", iss.Code, iss.Message)
		if iss.Component != "" {
			fmt.Fprintf(&b, " (component %q", iss.Component)
			if iss.Other != "" {
				fmt.Fprintf(&b, " vs %q", iss.Other)
			}
			b.WriteByte(')')
		}
		if iss.Token != "" {
			fmt.Fprintf(&b, " token %q", iss.Token)
		}
		if iss.Slot != "" {
			fmt.Fprintf(&b, " slot %q", iss.Slot)
		}
	}
	return b.String()
}
