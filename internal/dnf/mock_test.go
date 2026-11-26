package dnf

import (
	"context"
	"reflect"
	"testing"
)

func TestMockRecordsCalls(t *testing.T) {
	m := NewMock()
	m.Install(context.Background(), []string{"foot", "git"})
	m.Remove(context.Background(), []string{"git"})
	m.Upgrade(context.Background(), []string{"foot"})

	calls := m.Calls()
	want := []Call{
		{Verb: "install", Packages: []string{"foot", "git"}},
		{Verb: "remove", Packages: []string{"git"}},
		{Verb: "upgrade", Packages: []string{"foot"}},
	}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
}

func TestMockSuccess(t *testing.T) {
	m := NewMock()
	res := m.Install(context.Background(), []string{"foot"})
	if !res.OK || res.ExitCode != 0 {
		t.Fatalf("expected success, got %+v", res)
	}
	if !reflect.DeepEqual(res.Packages, []string{"foot"}) {
		t.Errorf("packages = %v", res.Packages)
	}
}

func TestMockFailVerb(t *testing.T) {
	m := NewMock()
	m.FailVerb = "install"
	m.FailExitCode = 1
	res := m.Install(context.Background(), []string{"x"})
	if res.OK {
		t.Fatal("expected failure")
	}
	if res.ExitCode != 1 {
		t.Errorf("exit = %d, want 1", res.ExitCode)
	}
	if res.Err != nil {
		t.Errorf("transaction failure must not set Err, got %v", res.Err)
	}
	// remove should still succeed
	ok := m.Remove(context.Background(), []string{"y"})
	if !ok.OK {
		t.Errorf("remove should succeed, got %+v", ok)
	}
}

func TestMockExecError(t *testing.T) {
	m := NewMock()
	m.FailErr = context.Canceled
	res := m.Install(context.Background(), []string{"x"})
	if res.Err != context.Canceled {
		t.Errorf("expected exec error, got %v", res.Err)
	}
}

func TestMockDryRun(t *testing.T) {
	m := NewMock()
	m.Dry = true
	if !m.DryRun() {
		t.Error("expected DryRun true")
	}
}

func TestMockQuery(t *testing.T) {
	m := NewMock()
	m.QueryResult = []PackageInfo{{Name: "foot", Installed: true}}
	m.QueryErr = nil
	info, err := m.Query(context.Background(), Query{Name: "foot", InstalledOnly: true})
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(info) != 1 || info[0].Name != "foot" {
		t.Errorf("query info = %v", info)
	}
	m.QueryErr = context.DeadlineExceeded
	if _, err := m.Query(context.Background(), Query{}); err == nil {
		t.Fatal("expected query error")
	}
}
