//go:build !demohistory

// The tag demohistory's main plays the demo's past instead of running a command.

package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// runMainEnv makes the test binary run core's main instead of its tests, with the command it holds.
const runMainEnv = "OPENFIEF_TEST_RUN_MAIN"

// TestMainFailureLogCarriesNoValue runs core's main on a connection string that the driver can't
// read and quotes back, and reads its log (GR-12).
func TestMainFailureLogCarriesNoValue(t *testing.T) {
	t.Parallel()
	if cmd := os.Getenv(runMainEnv); cmd != "" {
		os.Args = []string{"core", cmd}
		main()
		return
	}
	const value = "1234.56-PLN-of-PLTEST000010"
	child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestMainFailureLogCarriesNoValue$") //nolint:gosec // the test binary itself, with fixed arguments
	child.Env = append(os.Environ(), runMainEnv+"=migrate", dsnEnv+"=host=localhost port="+value)
	var stderr bytes.Buffer
	child.Stderr = &stderr
	if err := child.Run(); err == nil {
		t.Fatalf("core ran, want it to fail; its log: %s", &stderr)
	}
	if got := stderr.String(); !strings.Contains(got, "core failed") || strings.Contains(got, value) {
		t.Errorf("the log is %q, want core's failure without the value", got)
	}
}
