// Package box manages isolated rootless Podman project sandboxes ("veil boxes")
// so AI coding agents and builds can run safely without mutating the host OS.
package box

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	// DefaultImage is the base container image used for new project sandboxes.
	DefaultImage = "registry.fedoraproject.org/fedora:41"
	// LabelKey marks containers managed by veil box.
	LabelKey = "veilbox.box=true"
	// ContainerPrefix prefixes all managed sandbox container names.
	ContainerPrefix = "veilbox-"
)

// Runner abstracts command execution for testability.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
	Interactive(ctx context.Context, name string, args ...string) error
}

// ExecRunner executes real podman commands.
type ExecRunner struct{}

// Run executes a command and returns combined output.
func (ExecRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}

// Interactive executes a command attached to standard streams.
func (ExecRunner) Interactive(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// CreateOptions configures a new sandbox container.
type CreateOptions struct {
	Name      string
	Workspace string
	Image     string
	Stack     string
	Ports     []string
	DryRun    bool
}

// StackImage maps a friendly stack preset name to a container image.
func StackImage(stack string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(stack)) {
	case "", "fedora":
		return DefaultImage, nil
	case "node", "nextjs", "web":
		return "docker.io/library/node:22-bookworm", nil
	case "python", "python-ai", "ai":
		return "docker.io/library/python:3.12-slim", nil
	case "rust":
		return "docker.io/library/rust:1-slim", nil
	case "go", "golang":
		return "docker.io/library/golang:1.24-bookworm", nil
	default:
		return "", fmt.Errorf("unknown stack %q (supported: fedora, node, python-ai, rust, go)", stack)
	}
}

// Manager orchestrates veil box containers via a Runner.
type Manager struct {
	Bin    string
	Runner Runner
}

// NewManager returns a Manager backed by podman and ExecRunner.
func NewManager() *Manager {
	return &Manager{
		Bin:    "podman",
		Runner: ExecRunner{},
	}
}

// NormalizeName ensures a clean, prefixed container name.
func NormalizeName(raw string) string {
	clean := strings.TrimSpace(strings.ToLower(raw))
	clean = strings.ReplaceAll(clean, " ", "-")
	if clean == "" {
		clean = "workspace"
	}
	if strings.HasPrefix(clean, ContainerPrefix) {
		return clean
	}
	return ContainerPrefix + clean
}

// BuildCreateArgs constructs the podman run arguments for creating a sandbox.
func BuildCreateArgs(opts CreateOptions) ([]string, error) {
	ws := opts.Workspace
	if ws == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("resolve workspace: %w", err)
		}
		ws = cwd
	}
	absWS, err := filepath.Abs(ws)
	if err != nil {
		return nil, fmt.Errorf("abs workspace: %w", err)
	}

	name := opts.Name
	if name == "" {
		name = filepath.Base(absWS)
	}
	cName := NormalizeName(name)

	img := opts.Image
	if img == "" {
		var err error
		img, err = StackImage(opts.Stack)
		if err != nil {
			return nil, err
		}
	}

	args := []string{
		"run", "-d",
		"--name", cName,
		"--label", LabelKey,
		"--label", "veilbox.workspace=" + absWS,
		"-v", absWS + ":/workspace:Z",
		"-w", "/workspace",
	}
	for _, p := range opts.Ports {
		if strings.TrimSpace(p) != "" {
			args = append(args, "-p", strings.TrimSpace(p))
		}
	}
	args = append(args, img, "sleep", "infinity")
	return args, nil
}

// Create provisions a new isolated project sandbox.
func (m *Manager) Create(ctx context.Context, opts CreateOptions) (string, []string, error) {
	args, err := BuildCreateArgs(opts)
	if err != nil {
		return "", nil, err
	}
	if opts.DryRun {
		return "", args, nil
	}
	out, err := m.Runner.Run(ctx, m.Bin, args...)
	if err != nil {
		return out, args, fmt.Errorf("create box: %w (%s)", err, out)
	}
	return out, args, nil
}

// Enter opens an interactive shell inside an existing sandbox.
func (m *Manager) Enter(ctx context.Context, name string) error {
	cName := NormalizeName(name)
	return m.Runner.Interactive(ctx, m.Bin, "exec", "-it", cName, "bash")
}

// List returns formatted rows of managed sandboxes.
func (m *Manager) List(ctx context.Context) (string, error) {
	out, err := m.Runner.Run(ctx, m.Bin,
		"ps", "-a",
		"--filter", "label="+LabelKey,
		"--format", "table {{.Names}}\t{{.Status}}\t{{.Image}}\t{{.Ports}}",
	)
	if err != nil {
		return out, fmt.Errorf("list boxes: %w (%s)", err, out)
	}
	return out, nil
}

// Remove deletes a managed sandbox container.
func (m *Manager) Remove(ctx context.Context, name string) (string, error) {
	cName := NormalizeName(name)
	out, err := m.Runner.Run(ctx, m.Bin, "rm", "-f", cName)
	if err != nil {
		return out, fmt.Errorf("remove box %s: %w (%s)", cName, err, out)
	}
	return out, nil
}
