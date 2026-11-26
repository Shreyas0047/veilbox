// Package state implements persistent, atomic, versioned state for Veilbox v3.
//
// The state file (state.json) is the single authority for active_environment.
// The running compositor or graphical session is NOT inspected to determine
// activation; detection belongs to a later Doctor phase.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/Shreyas0047/veilbox/v3/internal/domain"
)

// Sentinels for distinguishable load outcomes.
var (
	// ErrNotFound is returned when the state file does not yet exist.
	ErrNotFound = errors.New("state file not found")
)

// Manager reads and writes the state record with atomic persistence.
type Manager struct {
	// Dir is the state directory (parent of the state file).
	Dir string
	// Path is the full path to the state file.
	Path string
}

// NewManager returns a Manager for the given state directory.
func NewManager(dir string) *Manager {
	return &Manager{Dir: dir, Path: ResolvePath(dir)}
}

// Exists reports whether the state file exists on disk.
func (m *Manager) Exists() bool {
	_, err := os.Stat(m.Path)
	return err == nil
}

// Load reads and validates the state record. If the file does not exist it
// returns ErrNotFound. Corrupt or semantically invalid state returns an error.
func (m *Manager) Load() (*domain.State, error) {
	data, err := os.ReadFile(m.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("reading state file %q: %w", m.Path, err)
	}

	var s domain.State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parsing state file %q: %w", m.Path, err)
	}
	if err := s.Validate(); err != nil {
		return nil, fmt.Errorf("state file %q invalid: %w", m.Path, err)
	}
	return &s, nil
}

// Save validates and atomically writes the state record. The parent directory
// is created if it does not exist. The write is atomic: data is written to a
// temporary file in the same directory, fsynced, then renamed over the target.
func (m *Manager) Save(s *domain.State) error {
	if err := s.Validate(); err != nil {
		return fmt.Errorf("refusing to save invalid state: %w", err)
	}
	s.Normalize()

	if err := os.MkdirAll(m.Dir, 0o755); err != nil {
		return fmt.Errorf("creating state directory %q: %w", m.Dir, err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding state: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(m.Dir, ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp state file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op if rename succeeded

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("writing temp state file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("syncing temp state file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp state file: %w", err)
	}
	if err := os.Rename(tmpName, m.Path); err != nil {
		return fmt.Errorf("atomic rename of state file: %w", err)
	}
	return nil
}
