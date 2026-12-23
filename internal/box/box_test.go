package box

import (
	"context"
	"strings"
	"testing"
)

type mockRunner struct {
	lastName string
	lastArgs []string
	out      string
	err      error
}

func (m *mockRunner) Run(_ context.Context, name string, args ...string) (string, error) {
	m.lastName = name
	m.lastArgs = args
	return m.out, m.err
}

func (m *mockRunner) Interactive(_ context.Context, name string, args ...string) error {
	m.lastName = name
	m.lastArgs = args
	return m.err
}

func TestNormalizeName(t *testing.T) {
	if got := NormalizeName("My App"); got != "veilbox-my-app" {
		t.Fatalf("expected veilbox-my-app, got %q", got)
	}
	if got := NormalizeName("veilbox-api"); got != "veilbox-api" {
		t.Fatalf("expected veilbox-api, got %q", got)
	}
	if got := NormalizeName(""); got != "veilbox-workspace" {
		t.Fatalf("expected veilbox-workspace, got %q", got)
	}
}

func TestBuildCreateArgs(t *testing.T) {
	args, err := BuildCreateArgs(CreateOptions{
		Name:      "webapp",
		Workspace: "/tmp/webapp",
		Image:     "node:22-alpine",
		Ports:     []string{"3000:3000"},
	})
	if err != nil {
		t.Fatalf("BuildCreateArgs: %v", err)
	}
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--name veilbox-webapp",
		"--label veilbox.box=true",
		"-v /tmp/webapp:/workspace:Z",
		"-p 3000:3000",
		"node:22-alpine sleep infinity",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in args %q", want, joined)
		}
	}
}

func TestStackImage(t *testing.T) {
	cases := map[string]string{
		"":          DefaultImage,
		"node":      "docker.io/library/node:22-bookworm",
		"python-ai": "docker.io/library/python:3.12-slim",
		"rust":      "docker.io/library/rust:1-slim",
		"go":        "docker.io/library/golang:1.24-bookworm",
	}
	for stack, want := range cases {
		got, err := StackImage(stack)
		if err != nil {
			t.Fatalf("StackImage(%q): %v", stack, err)
		}
		if got != want {
			t.Errorf("StackImage(%q) = %q, want %q", stack, got, want)
		}
	}
	if _, err := StackImage("cobol"); err == nil {
		t.Fatal("expected error for unknown stack")
	}
}

func TestManagerCreateDryRunAndRemove(t *testing.T) {
	mr := &mockRunner{out: "veilbox-demo"}
	mgr := &Manager{Bin: "podman", Runner: mr}

	_, args, err := mgr.Create(context.Background(), CreateOptions{
		Name:      "demo",
		Workspace: "/tmp/demo",
		DryRun:    true,
	})
	if err != nil {
		t.Fatalf("dry-run create: %v", err)
	}
	if mr.lastName != "" {
		t.Fatalf("expected dry-run not to invoke runner, got %q", mr.lastName)
	}
	if len(args) == 0 {
		t.Fatal("expected create args to be returned")
	}

	if _, err := mgr.Remove(context.Background(), "demo"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if mr.lastName != "podman" || strings.Join(mr.lastArgs, " ") != "rm -f veilbox-demo" {
		t.Fatalf("unexpected remove invocation: %s %v", mr.lastName, mr.lastArgs)
	}
}
