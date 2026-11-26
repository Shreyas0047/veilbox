package hooks

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Shreyas0047/veilbox/v3/internal/plan"
)

// writeScript creates an executable temp script under t.TempDir().
func writeScript(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}
	return p
}

func TestRunSuccess(t *testing.T) {
	p := writeScript(t, "ok.sh", "#!/bin/sh\nexit 0\n")
	res := Run(context.Background(), plan.HookAction{Command: p}, Options{VerifySecurity: false})
	if res.ExitCode != 0 || res.Err != nil {
		t.Fatalf("expected success, got %+v", res)
	}
}

func TestRunFailureExitCode(t *testing.T) {
	p := writeScript(t, "fail.sh", "#!/bin/sh\nexit 3\n")
	res := Run(context.Background(), plan.HookAction{Command: p}, Options{VerifySecurity: false})
	if res.ExitCode != 3 {
		t.Errorf("exit code = %d, want 3", res.ExitCode)
	}
	if res.Err != nil {
		t.Errorf("expected no exec err, got %v", res.Err)
	}
}

func TestRunTimeout(t *testing.T) {
	p := writeScript(t, "sleep.sh", "#!/bin/sh\nsleep 60\n")
	res := Run(context.Background(), plan.HookAction{Command: p, Timeout: 100 * time.Millisecond},
		Options{VerifySecurity: false, DefaultTimeout: time.Second})
	if !res.TimedOut {
		t.Errorf("expected timeout, got %+v", res)
	}
}

func TestRunEnvContext(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out")
	p := writeScript(t, "env.sh", "#!/bin/sh\necho \"$VEIL_TEST\" > "+out+"\nexit 0\n")
	_, err := os.Stat(out)
	if err == nil {
		t.Fatal("out should not exist yet")
	}
	res := Run(context.Background(), plan.HookAction{Command: p},
		Options{VerifySecurity: false, Env: []string{"VEIL_TEST=hello"}})
	if res.ExitCode != 0 {
		t.Fatalf("run failed: %+v", res)
	}
	data, _ := os.ReadFile(out)
	if strings.TrimSpace(string(data)) != "hello" {
		t.Errorf("env not passed: %q", string(data))
	}
}

func TestCheckExecutableRejectsGroupWritable(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "modewide")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := CheckExecutable(p); err == nil {
		t.Error("expected rejection for group/other-writable executable")
	}
}

func TestCheckExecutableRejectsNonRegular(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux-only")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "adirs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := CheckExecutable(filepath.Join(dir, "adirs")); err == nil {
		t.Error("expected rejection for directory")
	}
}

func TestForPhaseOrdering(t *testing.T) {
	hooks := []plan.HookAction{
		{Phase: plan.HookPreInstall, Command: "/a"},
		{Phase: plan.HookPostInstall, Command: "/b"},
		{Phase: plan.HookPreInstall, Command: "/c"},
	}
	pre := ForPhase(hooks, plan.HookPreInstall)
	if len(pre) != 2 || pre[0].Command != "/a" || pre[1].Command != "/c" {
		t.Errorf("pre hooks = %+v", pre)
	}
	post := ForPhase(hooks, plan.HookPostInstall)
	if len(post) != 1 || post[0].Command != "/b" {
		t.Errorf("post hooks = %+v", post)
	}
}
