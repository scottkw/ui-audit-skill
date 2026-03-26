package cmd

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// TestCommandTree verifies that the root Cobra command has all five expected
// subcommands registered: run, diagnose, redesign, verify, config.
func TestCommandTree(t *testing.T) {
	want := []string{"run", "diagnose", "redesign", "verify", "config"}

	// Collect the names of all direct subcommands of rootCmd.
	var got []string
	for _, sub := range rootCmd.Commands() {
		got = append(got, sub.Name())
	}

	for _, name := range want {
		if !slices.Contains(got, name) {
			t.Errorf("subcommand %q not registered on rootCmd; got: %v", name, got)
		}
	}
}

// TestHelpOutputListsAllSubcommands runs `go run ./cmd/ui-audit/ --help` as a
// subprocess and verifies that all five subcommand names appear in the output.
// This is the smoke test for CLI-01.
func TestHelpOutputListsAllSubcommands(t *testing.T) {
	want := []string{"run", "diagnose", "redesign", "verify", "config"}

	// go run resolves relative to the repo root, which is two levels up from this
	// package directory (internal/cmd). We use the module-relative path.
	cmd := exec.Command("go", "run", "./cmd/ui-audit/", "--help")
	// Set the working directory to the repo root so the module path resolves.
	cmd.Dir = "../.."

	out, err := cmd.CombinedOutput()
	// --help exits with code 0; cobra writes help to stdout.
	// Allow err only if it's an ExitError with code 0 (cobra does not error on --help).
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 0 {
			// exit code 0 wrapped in ExitError is fine
		} else {
			t.Fatalf("go run ./cmd/ui-audit/ --help failed: %v\noutput:\n%s", err, out)
		}
	}

	output := string(out)
	for _, name := range want {
		if !strings.Contains(output, name) {
			t.Errorf("--help output missing subcommand %q\nfull output:\n%s", name, output)
		}
	}
}
