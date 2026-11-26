package tests_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// veilBin is the compiled veil binary, built once in TestMain.
var veilBin string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "veil-bin-*")
	if err != nil {
		panic(err)
	}
	veilBin = filepath.Join(tmp, "veil")

	cmd := exec.Command("go", "build", "-o", veilBin, "./cmd/veil")
	cmd.Dir = ".."
	out, err := cmd.CombinedOutput()
	if err != nil {
		panic("building veil: " + err.Error() + ": " + string(out))
	}

	code := m.Run()
	os.RemoveAll(tmp)
	os.Exit(code)
}
