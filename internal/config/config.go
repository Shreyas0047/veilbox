// Package config applies generic configuration actions for Veilbox v3.
//
// The dispatcher treats each ConfigAction as opaque data and never branches on
// the environment or compositor name (architectural invariant). Environment-
// specific behavior and content live in environment-owned assets and manifests;
// this package only knows a small set of generic action types.
//
// REBUILD DECISION: This is a Phase 2 rebuild design and is NOT recovered
// historical implementation. Only the `install-file` action type is introduced
// in Phase 2; additional types are explicit future extensions.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"github.com/Shreyas0047/veilbox/v3/internal/plan"
)

// Supported generic action types.
const (
	// TypeInstallFile copies an environment-owned ContentSource to Target with
	// the declared Mode and Owner.
	TypeInstallFile = "install-file"
)

// Result describes the outcome of applying a set of config actions.
type Result struct {
	// Applied lists target paths successfully written this run.
	Applied []string
	// DryRun is true when nothing was written.
	DryRun bool
}

// Options control application.
type Options struct {
	// DryRun performs no writes and records what would be applied.
	DryRun bool
	// BaseDir prefixes ContentSource paths. Used only for isolated tests and
	// asset roots; empty in production (absolute manifest paths).
	BaseDir string
	// Now is overridable for deterministic tests.
	Now func() time.Time
}

// ErrUnknownType is returned when a config action uses an unsupported type.
var ErrUnknownType = errors.New("config: unknown action type")

// Apply executes the given config actions in ascending Order, generically, and
// returns a Result. It stops at the first failing action.
func Apply(actions []plan.ConfigAction, opts Options) (Result, error) {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	sorted := append([]plan.ConfigAction(nil), actions...)
	sortByOrder(sorted)

	res := Result{DryRun: opts.DryRun}
	for _, a := range sorted {
		switch a.Type {
		case TypeInstallFile:
			if err := applyInstallFile(a, opts, &res); err != nil {
				return res, err
			}
		case "":
			return res, errors.New("config: action type is empty")
		default:
			return res, fmt.Errorf("%w: %q", ErrUnknownType, a.Type)
		}
	}
	return res, nil
}

func applyInstallFile(a plan.ConfigAction, opts Options, res *Result) error {
	if a.Target == "" {
		return errors.New("config: install-file requires a target")
	}
	if a.ContentSource == "" {
		return errors.New("config: install-file requires a content_source")
	}
	src := a.ContentSource
	if opts.BaseDir != "" {
		src = filepath.Join(opts.BaseDir, a.ContentSource)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("config: read content %q: %w", src, err)
	}
	if err := os.MkdirAll(filepath.Dir(a.Target), 0o755); err != nil {
		return fmt.Errorf("config: mkdir %q: %w", filepath.Dir(a.Target), err)
	}
	if opts.DryRun {
		res.Applied = append(res.Applied, a.Target)
		return nil
	}
	mode := os.FileMode(0o644)
	if a.Mode != "" {
		if m, err := strconv.ParseUint(a.Mode, 8, 32); err == nil {
			mode = os.FileMode(m)
		}
	}
	if err := writeAtomic(a.Target, data, mode); err != nil {
		return err
	}
	res.Applied = append(res.Applied, a.Target)
	return nil
}

// writeAtomic writes data to path via temp+rename so a failed write never
// corrupts an existing config file.
func writeAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".veilcfg-*.tmp")
	if err != nil {
		return fmt.Errorf("config: create temp for %q: %w", path, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("config: write temp for %q: %w", path, err)
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return fmt.Errorf("config: chmod %q: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("config: sync %q: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("config: close %q: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("config: rename %q: %w", path, err)
	}
	return nil
}

func sortByOrder(actions []plan.ConfigAction) {
	sort.SliceStable(actions, func(i, j int) bool { return actions[i].Order < actions[j].Order })
}
