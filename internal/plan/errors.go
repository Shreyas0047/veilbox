package plan

import (
	"errors"
	"fmt"
)

// ErrCode is a stable, machine-readable identifier for a class of planning
// error. Codes are part of the public contract and must not change meaning.
type ErrCode string

// Planning error codes.
const (
	// ErrCodeInvalidSelection: the requested selection is invalid (e.g. empty
	// environment name).
	ErrCodeInvalidSelection ErrCode = "invalid-selection"
	// ErrCodeUnknownCatalogItem: a requested environment or capability does not
	// exist in the catalog.
	ErrCodeUnknownCatalogItem ErrCode = "unknown-catalog-item"
	// ErrCodeCompatibilityFailure: the compatibility preflight failed.
	ErrCodeCompatibilityFailure ErrCode = "compatibility-failure"
	// ErrCodeInvalidInstalledState: the provided installed state is invalid or
	// inconsistent with the catalog.
	ErrCodeInvalidInstalledState ErrCode = "invalid-installed-state"
	// ErrCodePlanningFailure: an internal planning error (e.g. builder
	// misconfiguration).
	ErrCodePlanningFailure ErrCode = "planning-failure"
	// ErrCodeNotInstalled: a removal was requested for an environment not in the
	// installed state.
	ErrCodeNotInstalled ErrCode = "not-installed"
)

// PlanningError is a typed, code-carrying error for planning failures.
type PlanningError struct {
	Code    ErrCode
	Message string
	Err     error // underlying error for wrapping
}

func (e *PlanningError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("plan: [%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("plan: [%s] %s", e.Code, e.Message)
}

func (e *PlanningError) Unwrap() error { return e.Err }

// Is implements error matching for errors.Is.
func (e *PlanningError) Is(target error) bool {
	var pe *PlanningError
	if errors.As(target, &pe) {
		return e.Code == pe.Code
	}
	return false
}

// NewInvalidSelectionError creates an error for an invalid selection.
func NewInvalidSelectionError(msg string) *PlanningError {
	return &PlanningError{Code: ErrCodeInvalidSelection, Message: msg}
}

// NewUnknownCatalogItemError creates an error for an unknown catalog item.
func NewUnknownCatalogItemError(itemType, name string) *PlanningError {
	return &PlanningError{
		Code:    ErrCodeUnknownCatalogItem,
		Message: fmt.Sprintf("unknown %s %q", itemType, name),
	}
}

// NewCompatibilityFailureError wraps a compatibility report into a planning error.
func NewCompatibilityFailureError(report *CompatReport) *PlanningError {
	msg := "compatibility preflight failed"
	if report != nil && len(report.Issues) > 0 {
		// Include first issue for context
		msg = fmt.Sprintf("compatibility preflight failed: %s", report.Issues[0].Message)
	}
	return &PlanningError{Code: ErrCodeCompatibilityFailure, Message: msg}
}

// NewInvalidInstalledStateError creates an error for invalid installed state.
func NewInvalidInstalledStateError(msg string) *PlanningError {
	return &PlanningError{Code: ErrCodeInvalidInstalledState, Message: msg}
}

// NewPlanningFailureError creates an error for an internal planning failure.
func NewPlanningFailureError(msg string, err error) *PlanningError {
	return &PlanningError{Code: ErrCodePlanningFailure, Message: msg, Err: err}
}

// NewNotInstalledError creates an error for attempting to remove an uninstalled environment.
func NewNotInstalledError(envName string) *PlanningError {
	return &PlanningError{
		Code:    ErrCodeNotInstalled,
		Message: fmt.Sprintf("environment %q is not installed", envName),
	}
}

// --- CompatReport alias for error construction ---

// CompatReport is a local alias to avoid import cycles when constructing
// compatibility failure errors. The actual type is compat.CompatReport.
type CompatReport struct {
	Valid  bool
	Issues []CompatIssue
}

// CompatIssue mirrors compat.CompatibilityIssue for error construction.
type CompatIssue struct {
	Code    string
	Message string
}
