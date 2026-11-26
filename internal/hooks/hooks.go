// Package hooks executes declarative lifecycle hooks for Veilbox v3.
//
// Hooks are external executables declared by environment/RPM manifests and
// executed generically. The engine never branches on environment or compositor
// names; the hook command and its behavior are owned by the manifest.
//
// REBUILD DECISION (D2): declarative external executables, NOT a Go plugin
// system. System hooks are verified before execution (RPM-owned, root-owned,
// not writable by group/others) and run in the invoking privilege context.
package hooks

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"syscall"
	"time"

	"github.com/Shreyas0047/veilbox/v3/internal/plan"
)

// DefaultTimeout bounds a hook when the action does not declare one.
const DefaultTimeout = 30 * time.Second

// Options control hook execution.
type Options struct {
	// Out and Err receive streamed hook output. When nil, output is captured
	// and only surfaced on failure/verbose via the returned Result.
	Out io.Writer
	Err io.Writer
	// Env are extra environment variables (KEY=VALUE) passed to the hook.
	Env []string
	// DefaultTimeout is applied when the hook action declares none.
	DefaultTimeout time.Duration
	// VerifySecurity enforces the RPM/root/not-group-writable precondition
	// before executing. Tests disable this to run temp scripts.
	VerifySecurity bool
}

// Result describes a completed hook run.
type Result struct {
	// ExitCode is 0 on success.
	ExitCode int
	// Output is captured output when streaming writers are nil.
	Output string
	// Err holds exec-level failures (command not found, context timeout).
	Err error
	// TimedOut is true when the hook exceeded its timeout.
	TimedOut bool
}

// Run executes the given hook action with the given context and options.
func Run(ctx context.Context, action plan.HookAction, opts Options) Result {
	if opts.DefaultTimeout == 0 {
		opts.DefaultTimeout = DefaultTimeout
	}

	timeout := action.Timeout
	if timeout == 0 {
		timeout = opts.DefaultTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if opts.VerifySecurity {
		if err := CheckExecutable(action.Command); err != nil {
			return Result{ExitCode: -1, Err: fmt.Errorf("hook %q refused: %w", action.Command, err)}
		}
	}

	cmd := exec.CommandContext(runCtx, action.Command, action.Args...)
	cmd.Env = append(cmd.Environ(), opts.Env...)
	// Run the hook in its own process group and, on timeout/context cancel,
	// kill the whole group. Otherwise a grandchild (e.g. `sh` spawning
	// `sleep`) keeps pipes open and blocks Wait until it exits on its own.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	var capture bytes.Buffer
	if opts.Out != nil {
		cmd.Stdout = opts.Out
	} else {
		cmd.Stdout = &capture
	}
	if opts.Err != nil {
		cmd.Stderr = opts.Err
	} else {
		cmd.Stderr = &capture
	}

	if err := cmd.Run(); err != nil {
		if runCtx.Err() == context.DeadlineExceeded {
			return Result{ExitCode: -1, Output: capture.String(), Err: err, TimedOut: true}
		}
		if ee, ok := err.(*exec.ExitError); ok {
			return Result{ExitCode: ee.ExitCode(), Output: capture.String()}
		}
		return Result{ExitCode: -1, Output: capture.String(), Err: err}
	}
	return Result{ExitCode: 0, Output: capture.String()}
}
