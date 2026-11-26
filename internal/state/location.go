package state

import (
	"os"
	"path/filepath"
)

// Default directory and filename constants.
const (
	// DefaultStateDir is the system location used when no override is set.
	DefaultStateDir = "/var/lib/veilbox"
	// StateFilename is the state record file within the state directory.
	StateFilename = "state.json"
)

// Environment variable override for the state directory.
const (
	EnvStateDir = "VEILBOX_STATE_DIR"
)

// ResolveDir returns the state directory to use, applying precedence:
//
//	CLI flag  (passed explicitly) > VEILBOX_STATE_DIR > DefaultStateDir
//
// Each override is expanded relative to the current working directory via
// filepath.Abs.
func ResolveDir(flagDir string) (string, error) {
	if flagDir != "" {
		return filepath.Abs(flagDir)
	}
	if env := os.Getenv(EnvStateDir); env != "" {
		return filepath.Abs(env)
	}
	return filepath.Clean(DefaultStateDir), nil
}

// ResolvePath returns the full path to the state file for the given state
// directory.
func ResolvePath(stateDir string) string {
	return filepath.Join(stateDir, StateFilename)
}
