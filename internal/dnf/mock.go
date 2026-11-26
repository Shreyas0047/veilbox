package dnf

import (
	"context"
	"sync"
)

// Call records one mock transaction invocation for deterministic assertions.
type Call struct {
	// Verb is install/remove/upgrade.
	Verb     string
	Packages []string
}

// Mock is a scripted, non-mutating Transactor for tests. It never touches a
// real package manager or the system.
type Mock struct {
	mu    sync.Mutex
	calls []Call
	// FailVerb makes transactions on the given verb return a failure.
	FailVerb string
	// FailExitCode is the exit code reported for failed transactions.
	FailExitCode int
	// FailErr simulates an exec-level failure (context/executable).
	FailErr error
	// QueryResult is the canned query response.
	QueryResult []PackageInfo
	// QueryErr simulates a query failure when non-nil.
	QueryErr error
	// Dry simulates dry-run behavior.
	Dry bool
}

// NewMock returns an empty, always-success mock.
func NewMock() *Mock { return &Mock{FailExitCode: 1} }

// record appends a call and returns whether it should fail.
func (m *Mock) record(verb string, packages []string) Result {
	m.mu.Lock()
	m.calls = append(m.calls, Call{Verb: verb, Packages: append([]string(nil), packages...)})
	fail := verb == m.FailVerb
	failCode := m.FailExitCode
	execErr := m.FailErr
	m.mu.Unlock()

	if execErr != nil {
		return Result{OK: false, ExitCode: -1, Packages: append([]string(nil), packages...), Err: execErr}
	}
	if fail {
		return Result{OK: false, ExitCode: failCode, Packages: append([]string(nil), packages...)}
	}
	return Result{OK: true, ExitCode: 0, Packages: append([]string(nil), packages...)}
}

// Install records an install call.
func (m *Mock) Install(_ context.Context, packages []string) Result {
	return m.record("install", packages)
}

// Remove records a remove call.
func (m *Mock) Remove(_ context.Context, packages []string) Result {
	return m.record("remove", packages)
}

// Upgrade records an upgrade call.
func (m *Mock) Upgrade(_ context.Context, packages []string) Result {
	return m.record("upgrade", packages)
}

// Query returns the canned query result/failure.
func (m *Mock) Query(_ context.Context, _ Query) ([]PackageInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.QueryErr != nil {
		return nil, m.QueryErr
	}
	return m.QueryResult, nil
}

// DryRun reports the mock dry-run mode.
func (m *Mock) DryRun() bool { return m.Dry }

// Calls returns a snapshot of recorded calls (deterministic order of call).
func (m *Mock) Calls() []Call {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Call(nil), m.calls...)
}

// LastCall returns the most recent recorded call.
func (m *Mock) LastCall() (Call, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.calls) == 0 {
		return Call{}, false
	}
	return m.calls[len(m.calls)-1], true
}
