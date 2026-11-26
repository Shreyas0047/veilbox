package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Shreyas0047/veilbox/v3/internal/plan"
)

func TestApplyInstallFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "content")
	target := filepath.Join(dir, "out", "config")
	if err := os.WriteFile(src, []byte("hello-config"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Apply([]plan.ConfigAction{
		{Type: TypeInstallFile, Target: target, ContentSource: src, Order: 1},
	}, Options{})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if len(res.Applied) != 1 || res.Applied[0] != target {
		t.Errorf("applied = %v", res.Applied)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if string(data) != "hello-config" {
		t.Errorf("content = %q", string(data))
	}
}

func TestApplyIsDeterministicByOrder(t *testing.T) {
	dir := t.TempDir()
	srcA := filepath.Join(dir, "a")
	srcB := filepath.Join(dir, "b")
	target := filepath.Join(dir, "merged")
	_ = os.WriteFile(srcA, []byte("A"), 0o644)
	_ = os.WriteFile(srcB, []byte("B"), 0o644)

	// Ascending order applies; the higher-order action applies last, so the
	// target ends with B (order 2 applied after order 1).
	res, err := Apply([]plan.ConfigAction{
		{Type: TypeInstallFile, Target: target, ContentSource: srcB, Order: 2},
		{Type: TypeInstallFile, Target: target, ContentSource: srcA, Order: 1},
	}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Applied) != 2 {
		t.Fatalf("applied = %v", res.Applied)
	}
	data, _ := os.ReadFile(target)
	if string(data) != "B" {
		t.Errorf("final content = %q, want B (higher order applies last)", string(data))
	}
}

func TestApplyDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "content")
	target := filepath.Join(dir, "out", "config")
	_ = os.WriteFile(src, []byte("x"), 0o644)
	res, err := Apply([]plan.ConfigAction{
		{Type: TypeInstallFile, Target: target, ContentSource: src},
	}, Options{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Applied) != 1 {
		t.Errorf("dry-run should still report applied target, got %v", res.Applied)
	}
	if _, err := os.Stat(target); err == nil {
		t.Error("dry-run must not write target file")
	}
}

func TestApplyUnknownType(t *testing.T) {
	_, err := Apply([]plan.ConfigAction{
		{Type: "bogus", Target: "/x", ContentSource: "/y"},
	}, Options{})
	if !errors.Is(err, ErrUnknownType) {
		t.Errorf("expected ErrUnknownType, got %v", err)
	}
}

func TestApplyEmptyType(t *testing.T) {
	_, err := Apply([]plan.ConfigAction{{Target: "/x"}}, Options{})
	if err == nil {
		t.Fatal("expected error for empty type")
	}
}
