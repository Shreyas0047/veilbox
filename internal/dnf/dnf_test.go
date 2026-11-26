package dnf

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// writeFakeDnf creates an executable shell script at <bin> that appends its
// argv to a log file and exits with the given code. It returns the bin path.
func writeFakeDnf(t *testing.T, dir, logPath string, exitCode int) string {
	t.Helper()
	bin := filepath.Join(dir, "dnf")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >> " + shellQuote(logPath) + "\nexit " + strconv.Itoa(exitCode) + "\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake dnf: %v", err)
	}
	return bin
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }

func TestSubprocessInstallRecordsArgsAndSucceeds(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "log")
	bin := writeFakeDnf(t, dir, logPath, 0)
	s := NewSubprocess(Config{Bin: bin})

	res := s.Install(context.Background(), []string{"foot", "neovim"})
	if !res.OK {
		t.Fatalf("expected success, got %+v", res)
	}
	if res.ExitCode != 0 {
		t.Errorf("exit code = %d, want 0", res.ExitCode)
	}
	data, _ := os.ReadFile(logPath)
	line := strings.TrimSpace(string(data))
	if !strings.Contains(line, "install") || !strings.Contains(line, "foot") {
		t.Errorf("expected install args in log, got %q", line)
	}
}

func TestSubprocessFailureMapsExitCode(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "log")
	bin := writeFakeDnf(t, dir, logPath, 3)
	s := NewSubprocess(Config{Bin: bin})

	res := s.Install(context.Background(), []string{"foo"})
	if res.OK {
		t.Fatal("expected failure")
	}
	if res.ExitCode != 3 {
		t.Errorf("exit code = %d, want 3", res.ExitCode)
	}
	if res.Err != nil {
		t.Errorf("transaction failure must not set Err, got %v", res.Err)
	}
}

func TestSubprocessDryRunFlag(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "log")
	bin := writeFakeDnf(t, dir, logPath, 0)
	s := NewSubprocess(Config{Bin: bin, DryRun: true})

	if !s.DryRun() {
		t.Error("expected DryRun true")
	}
	s.Remove(context.Background(), []string{"x"})
	data, _ := os.ReadFile(logPath)
	line := strings.TrimSpace(string(data))
	if !strings.Contains(line, "remove") {
		t.Errorf("expected remove verb, got %q", line)
	}
}

func TestSubprocessMissingBinExecError(t *testing.T) {
	s := NewSubprocess(Config{Bin: filepath.Join(t.TempDir(), "does-not-exist")})
	res := s.Upgrade(context.Background(), []string{"y"})
	// exec error -> Err non-nil (not a transaction failure).
	if res.Err == nil {
		t.Fatalf("expected exec error, got %+v", res)
	}
}
