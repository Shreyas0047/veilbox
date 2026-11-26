// Package dnf abstracts package transactions behind a minimal interface with a
// real `dnf` subprocess wrapper and a mock for tests.
//
// The abstraction keeps dnf as the tool of record while allowing the lifecycle
// engine to stay testable without any real package manager or system mutation.
//
// REBUILD DECISION (D1): This subprocess wrapper design is a Phase 2 rebuild
// decision; it is NOT recovered historical implementation. libdnf Go bindings
// are deliberately avoided to keep the module dependency-light (no cgo).
package dnf

import "context"

// Query identifies a package lookup.
type Query struct {
	// Name is the package name (or a subquery against a field).
	Name string
	// InstalledOnly restricts results to installed packages.
	InstalledOnly bool
}

// PackageInfo is a single query result row.
type PackageInfo struct {
	Name      string
	Version   string
	Installed bool
}

// Result is the outcome of a single dnf operation.
type Result struct {
	// OK is true when the operation produced a successful transaction.
	OK bool
	// ExitCode is the raw dnf exit code (0 on success).
	ExitCode int
	// Stdout and Stderr capture streamed output (populated per config).
	Stdout string
	Stderr string
	// Packages lists the affected package names of the transaction (best-effort;
	// derived from the plan's explicit list, not parsed from dnf output).
	Packages []string
	// Err is non-nil only when the underlying execution failed before dnf could
	// run (e.g. context cancelled, executable missing). Transaction failures are
	// represented by OK=false + ExitCode, not Err.
	Err error
}

// Transactor is the minimal package-transaction abstraction.
//
// Implementations must be safe for use by the lifecycle engine and, for the
// real wrapper, run `dnf` as an external process. The mock records calls for
// deterministic test assertions.
type Transactor interface {
	// Install installs the given packages. DryRun implementations perform no
	// real transaction and record what would be done.
	Install(ctx context.Context, packages []string) Result
	// Remove removes the given packages.
	Remove(ctx context.Context, packages []string) Result
	// Upgrade upgrades the given packages.
	Upgrade(ctx context.Context, packages []string) Result
	// Query returns package information.
	Query(ctx context.Context, query Query) ([]PackageInfo, error)
	// DryRun reports whether this transactor is a non-mutating preview.
	DryRun() bool
}
