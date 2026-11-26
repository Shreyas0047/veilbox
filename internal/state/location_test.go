package state

import (
	"path/filepath"
	"testing"
)

func TestResolveDirPrecedenceFlag(t *testing.T) {
	t.Setenv(EnvStateDir, "/env/dir")
	got, err := ResolveDir("/flag/dir")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got != "/flag/dir" {
		t.Fatalf("expected flag dir to win, got %q", got)
	}
}

func TestResolveDirEnvFallback(t *testing.T) {
	t.Setenv(EnvStateDir, "/env/dir")
	got, err := ResolveDir("")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got != "/env/dir" {
		t.Fatalf("expected env dir, got %q", got)
	}
}

func TestResolveDirEnvRelative(t *testing.T) {
	t.Setenv(EnvStateDir, "relative/path")
	got, err := ResolveDir("")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	abs, _ := filepath.Abs("relative/path")
	if got != abs {
		t.Fatalf("expected absoluted env dir, got %q", got)
	}
}

func TestResolveDirDefault(t *testing.T) {
	t.Setenv(EnvStateDir, "")
	got, err := ResolveDir("")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if got != DefaultStateDir {
		t.Fatalf("expected default %q, got %q", DefaultStateDir, got)
	}
}
