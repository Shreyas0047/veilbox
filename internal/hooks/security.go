package hooks

import (
	"fmt"
	"os"
	"syscall"
)

// CheckExecutable verifies a hook executable satisfies the Phase 2 security
// precondition (D6): it must be owned by root (uid 0), not writable by the
// group or others, and must refer to a regular file.
//
// This is a lightweight, deterministic filesystem check. Real RPM ownership
// provenance is enforced by way of the package manager delivering these files;
// the mode/owner check here is the runtime gate.
func CheckExecutable(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %q: %w", path, err)
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("%q is not a regular file", path)
	}
	info, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("%q: cannot read ownership metadata", path)
	}
	if info.Uid != 0 {
		return fmt.Errorf("%q is not owned by root (uid %d)", path, info.Uid)
	}
	perm := st.Mode().Perm()
	// Reject group/other writable (0o022). Root-owned and 0755-style is
	// acceptable; 0777 or group-writable is rejected.
	if perm&0o022 != 0 {
		return fmt.Errorf("%q is writable by group/others (mode %o)", path, perm)
	}
	return nil
}
