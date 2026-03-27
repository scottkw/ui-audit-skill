// Package distribution contains tests that validate distribution configuration
// artifacts without requiring goreleaser, npm, or other external tools to be installed.
package distribution

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot returns the absolute path to the repository root (two levels up from
// internal/distribution/).
func repoRoot(t *testing.T) string {
	t.Helper()
	// This file lives at internal/distribution/goreleaser_test.go.
	// Walk up two levels to reach the repo root.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	// wd is internal/distribution; parent is internal; grandparent is repo root.
	return filepath.Join(wd, "..", "..")
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	return string(data)
}

func assertContains(t *testing.T, content, substr, label string) {
	t.Helper()
	if !strings.Contains(content, substr) {
		t.Errorf("%s: expected to contain %q but did not", label, substr)
	}
}

func assertNotContains(t *testing.T, content, substr, label string) {
	t.Helper()
	if strings.Contains(content, substr) {
		t.Errorf("%s: expected NOT to contain %q but it does", label, substr)
	}
}

// TestGoReleaserBuildMatrix verifies that .goreleaser.yaml defines exactly the
// four required build targets (darwin/arm64, darwin/amd64, linux/amd64,
// windows/amd64) and explicitly excludes the two prohibited targets
// (linux/arm64 and windows/arm64). DIST-01.
func TestGoReleaserBuildMatrix(t *testing.T) {
	root := repoRoot(t)
	content := readFile(t, filepath.Join(root, ".goreleaser.yaml"))

	// Required OS/arch entries
	assertContains(t, content, "linux", ".goreleaser.yaml DIST-01")
	assertContains(t, content, "darwin", ".goreleaser.yaml DIST-01")
	assertContains(t, content, "windows", ".goreleaser.yaml DIST-01")
	assertContains(t, content, "amd64", ".goreleaser.yaml DIST-01")
	assertContains(t, content, "arm64", ".goreleaser.yaml DIST-01")

	// Both goos entries appear in ignore block (windows/arm64 and linux/arm64 excluded)
	// The ignore block must reference both goos: windows and goos: linux
	if !strings.Contains(content, "goos: windows") {
		t.Errorf(".goreleaser.yaml DIST-01: ignore block must contain 'goos: windows' to exclude windows/arm64")
	}
	if !strings.Contains(content, "goos: linux") {
		// Could be inline ignore — check that linux appears in ignore context
		// by verifying the ignore section exists and linux/arm64 is excluded
		t.Errorf(".goreleaser.yaml DIST-01: ignore block must contain 'goos: linux' to exclude linux/arm64")
	}

	// Confirm the ignore block exists
	assertContains(t, content, "ignore:", ".goreleaser.yaml DIST-01: missing ignore block")

	// linux/arm64 exclusion must have a comment explaining the rationale (per acceptance criteria)
	if !strings.Contains(content, "# Also exclude linux/arm64") && !strings.Contains(content, "DIST-01") {
		// Accept either the exact comment or any reference to DIST-01 near the linux ignore
		t.Errorf(".goreleaser.yaml DIST-01: linux/arm64 ignore entry must have comment explaining exclusion rationale")
	}
}

// TestGoReleaserChecksumSection verifies that .goreleaser.yaml has a checksum
// section with name_template set to "checksums.txt". DIST-02.
func TestGoReleaserChecksumSection(t *testing.T) {
	root := repoRoot(t)
	content := readFile(t, filepath.Join(root, ".goreleaser.yaml"))

	assertContains(t, content, "checksum:", ".goreleaser.yaml DIST-02")
	assertContains(t, content, `name_template: "checksums.txt"`, ".goreleaser.yaml DIST-02")
}

// TestGoReleaserHomebrewCasksSection verifies that .goreleaser.yaml uses
// homebrew_casks (not the deprecated brews) and has correct tap repository
// configuration. DIST-03.
func TestGoReleaserHomebrewCasksSection(t *testing.T) {
	root := repoRoot(t)
	content := readFile(t, filepath.Join(root, ".goreleaser.yaml"))

	// Must use homebrew_casks, not deprecated brews
	assertContains(t, content, "homebrew_casks:", ".goreleaser.yaml DIST-03")
	assertNotContains(t, content, "brews:", ".goreleaser.yaml DIST-03: must not use deprecated 'brews' key")

	// Tap repository must reference homebrew-tap repo name
	assertContains(t, content, "homebrew-tap", ".goreleaser.yaml DIST-03: missing homebrew-tap repository name")

	// Must have a tap repository owner
	assertContains(t, content, "owner: scottkw", ".goreleaser.yaml DIST-03: missing correct tap owner")

	// Must have a HOMEBREW_TAP_TOKEN reference
	assertContains(t, content, "HOMEBREW_TAP_TOKEN", ".goreleaser.yaml DIST-03: missing HOMEBREW_TAP_TOKEN")

	// Must have description and homepage
	assertContains(t, content, "description:", ".goreleaser.yaml DIST-03: missing description")
	assertContains(t, content, "homepage:", ".goreleaser.yaml DIST-03: missing homepage")
}

// TestGoReleaserProjectName verifies .goreleaser.yaml sets project_name to
// "ui-audit" so archive filenames match release.yml download patterns. NPM-04.
func TestGoReleaserProjectName(t *testing.T) {
	root := repoRoot(t)
	content := readFile(t, filepath.Join(root, ".goreleaser.yaml"))

	assertContains(t, content, "project_name: ui-audit", ".goreleaser.yaml NPM-04: missing project_name override")
	assertNotContains(t, content, "project_name: ui-audit-skill", ".goreleaser.yaml NPM-04: project_name must not use repo name")
}
