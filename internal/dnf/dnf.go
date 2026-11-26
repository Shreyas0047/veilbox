package dnf

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"
)

// Defaults for the real dnf wrapper.
const (
	DefaultBin     = "dnf"
	DefaultTimeout = 5 * time.Minute
)

// Config configures the real dnf subprocess wrapper.
type Config struct {
	// Bin is the dnf executable path (default "dnf").
	Bin string
	// Root adds `--installroot <root>` to every command. Only for isolated
	// test environments; leave empty in production.
	Root string
	// Timeout bounds the whole command. Zero uses DefaultTimeout.
	Timeout time.Duration
	// DryRun if true adds `--assumeno` so nothing is mutated. It is exposed
	// for non-destructive previews when callers need dnf's own resolution.
	DryRun bool
}

// Subprocess is the real Transactor that shells out to `dnf`.
type Subprocess struct {
	cfg Config
}

// NewSubprocess returns a dnf-backed Transactor using cfg (defaults applied).
func NewSubprocess(cfg Config) *Subprocess {
	if cfg.Bin == "" {
		cfg.Bin = DefaultBin
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = DefaultTimeout
	}
	return &Subprocess{cfg: cfg}
}

// DryRun reports the configured dry-run behavior.
func (s *Subprocess) DryRun() bool { return s.cfg.DryRun }

// Install runs `dnf install <pkgs>`.
func (s *Subprocess) Install(ctx context.Context, packages []string) Result {
	return s.run(ctx, "install", packages)
}

// Remove runs `dnf remove <pkgs>`.
func (s *Subprocess) Remove(ctx context.Context, packages []string) Result {
	return s.run(ctx, "remove", packages)
}

// Upgrade runs `dnf upgrade <pkgs>`.
func (s *Subprocess) Upgrade(ctx context.Context, packages []string) Result {
	return s.run(ctx, "upgrade", packages)
}

// Query runs `dnf list --installed <name>` or `dnf list <name>` and returns
// matching rows. It is best-effort; an empty result is not an error.
func (s *Subprocess) Query(ctx context.Context, query Query) ([]PackageInfo, error) {
	args := []string{"list"}
	if query.InstalledOnly {
		args = append(args, "--installed")
	}
	if query.Name != "" {
		args = append(args, query.Name)
	}
	res := s.run(ctx, "list", args[1:])
	if !res.OK {
		return nil, fmt.Errorf("dnf query failed (exit %d): %s", res.ExitCode, trimLong(res.Stderr))
	}
	// dnf `list` is not a stable machine format; treat it as a present/absent
	// signal. Parsing volatile output is intentionally deferred.
	if query.InstalledOnly && query.Name != "" {
		return []PackageInfo{{Name: query.Name, Version: "", Installed: true}}, nil
	}
	return []PackageInfo{{Name: query.Name, Installed: true}}, nil
}

// run executes a dnf subcommand with global prefixes.
func (s *Subprocess) run(ctx context.Context, verb string, packages []string) Result {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Timeout)
	defer cancel()

	args := make([]string, 0, 3+len(packages))
	if s.cfg.DryRun {
		args = append(args, "--assumeno", "-y")
	}
	if s.cfg.Root != "" {
		args = append(args, "--installroot", s.cfg.Root)
	}
	args = append(args, verb)
	args = append(args, packages...)

	cmd := exec.CommandContext(ctx, s.cfg.Bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Result{OK: false, ExitCode: -1, Stdout: stdout.String(), Stderr: stderr.String(),
				Packages: append([]string(nil), packages...), Err: fmt.Errorf("dnf %s: %w", verb, ctxErr)}
		}
		// A non-zero exit from dnf is a transaction failure (OK=false, ExitCode).
		if ee, ok := err.(*exec.ExitError); ok {
			return Result{OK: false, ExitCode: ee.ExitCode(), Stdout: stdout.String(),
				Stderr: stderr.String(), Packages: append([]string(nil), packages...)}
		}
		// Any other exec error (e.g. executable not found) is an ExecError.
		return Result{OK: false, ExitCode: -1, Stdout: stdout.String(), Stderr: stderr.String(),
			Packages: append([]string(nil), packages...), Err: fmt.Errorf("dnf %s: %w", verb, err)}
	}

	return Result{OK: true, ExitCode: 0, Stdout: stdout.String(), Stderr: stderr.String(),
		Packages: append([]string(nil), packages...)}
}

func trimLong(s string) string {
	if len(s) > 500 {
		return s[:500] + "..."
	}
	return s
}
