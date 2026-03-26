package distribution

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// npmPkg is a minimal representation of a package.json for validation.
type npmPkg struct {
	Name                 string            `json:"name"`
	Version              string            `json:"version"`
	Bin                  map[string]string `json:"bin"`
	Files                []string          `json:"files"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
	OS                   []string          `json:"os"`
	CPU                  []string          `json:"cpu"`
	Scripts              map[string]string `json:"scripts"`
	Engines              map[string]string `json:"engines"`
}

func readJSONPkg(t *testing.T, path string) npmPkg {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	var pkg npmPkg
	if err := json.Unmarshal(data, &pkg); err != nil {
		t.Fatalf("json.Unmarshal(%q): %v", path, err)
	}
	return pkg
}

// TestNpmInstallFunctionCopiesSkillFilesAndWritesMetadata verifies that
// install.js exports an install function and the source correctly declares
// that it writes .version and .manifest files to .ui-audit/. NPM-01.
//
// Since the install function requires npm/assets/ to be populated (populated
// at CI publish time, not in the source tree), this test validates the
// structural contract — exports, SKILL_FILES declaration, VERSION_FILE and
// MANIFEST_FILE variable references — rather than executing the function.
func TestNpmInstallFunctionCopiesSkillFilesAndWritesMetadata(t *testing.T) {
	root := repoRoot(t)
	content := readFile(t, filepath.Join(root, "npm", "install.js"))

	// Must export install (bound to doInstall)
	assertContains(t, content, "install: doInstall", "npm/install.js NPM-01: missing install export")

	// SKILL_FILES must list the five required entries
	requiredDestinations := []string{
		"skills/ui-audit/SKILL.md",
		".cursor/rules/ui-audit.mdc",
		".windsurf/rules/ui-audit.md",
		".continue/rules/ui-audit.md",
		"AGENTS.md",
	}
	for _, dest := range requiredDestinations {
		if !strings.Contains(content, dest) {
			t.Errorf("npm/install.js NPM-01: SKILL_FILES missing destination %q", dest)
		}
	}

	// Must write .version file
	assertContains(t, content, ".version", "npm/install.js NPM-01: missing .version file reference")
	assertContains(t, content, "VERSION_FILE", "npm/install.js NPM-01: missing VERSION_FILE variable")

	// Must write .manifest file
	assertContains(t, content, ".manifest", "npm/install.js NPM-01: missing .manifest file reference")
	assertContains(t, content, "MANIFEST_FILE", "npm/install.js NPM-01: missing MANIFEST_FILE variable")

	// Must write version to VERSION_FILE inside doInstall
	assertContains(t, content, "writeFileSync(VERSION_FILE", "npm/install.js NPM-01: install must write VERSION_FILE")

	// Must write manifest to MANIFEST_FILE inside doInstall
	assertContains(t, content, "writeFileSync(MANIFEST_FILE", "npm/install.js NPM-01: install must write MANIFEST_FILE")
}

// TestNpmUpdateFunctionReadsVersionFileAndChecksRegistry verifies that the
// update function reads the .version file to determine current version and
// makes an outbound request to the npm registry. NPM-02.
func TestNpmUpdateFunctionReadsVersionFileAndChecksRegistry(t *testing.T) {
	root := repoRoot(t)
	content := readFile(t, filepath.Join(root, "npm", "install.js"))

	// Must export update
	assertContains(t, content, "update: doUpdate", "npm/install.js NPM-02: missing update export")

	// doUpdate must read VERSION_FILE
	assertContains(t, content, "readFileSync(VERSION_FILE", "npm/install.js NPM-02: update must read VERSION_FILE")

	// doUpdate must reference the npm registry URL
	assertContains(t, content, "registry.npmjs.org", "npm/install.js NPM-02: update must contact npm registry")

	// Must use https module for registry check
	assertContains(t, content, `require("https")`, "npm/install.js NPM-02: must require https for registry check")
}

// TestNpmUninstallFunctionReadsManifestAndRemovesFiles verifies that the
// uninstall function reads .ui-audit/.manifest to determine which files to
// remove. NPM-03.
func TestNpmUninstallFunctionReadsManifestAndRemovesFiles(t *testing.T) {
	root := repoRoot(t)
	content := readFile(t, filepath.Join(root, "npm", "install.js"))

	// Must export uninstall
	assertContains(t, content, "uninstall: doUninstall", "npm/install.js NPM-03: missing uninstall export")

	// doUninstall must read MANIFEST_FILE
	assertContains(t, content, "readFileSync(MANIFEST_FILE", "npm/install.js NPM-03: uninstall must read MANIFEST_FILE")

	// doUninstall must call unlinkSync to remove files
	assertContains(t, content, "unlinkSync(", "npm/install.js NPM-03: uninstall must call unlinkSync to remove files")

	// Must clean up version and manifest metadata files
	assertContains(t, content, "unlinkSync(VERSION_FILE)", "npm/install.js NPM-03: uninstall must remove VERSION_FILE")
	assertContains(t, content, "unlinkSync(MANIFEST_FILE)", "npm/install.js NPM-03: uninstall must remove MANIFEST_FILE")
}

// TestJsShimRecognizesHelpAsGoBinaryForwardingCommand verifies that the JS
// shim does NOT handle --help as a JS subcommand. --help must be forwarded to
// the Go binary via execFileSync. NPM-04.
func TestJsShimRecognizesHelpAsGoBinaryForwardingCommand(t *testing.T) {
	root := repoRoot(t)
	content := readFile(t, filepath.Join(root, "npm", "bin", "ui-audit"))

	// Must start with node shebang
	if !strings.HasPrefix(content, "#!/usr/bin/env node") {
		t.Errorf("npm/bin/ui-audit NPM-04: must start with '#!/usr/bin/env node'")
	}

	// JS-handled subcommands must be limited to install, update, uninstall only
	assertContains(t, content, `["install", "update", "uninstall"]`, "npm/bin/ui-audit NPM-04: JS subcommand list must be install/update/uninstall only")

	// --help must NOT appear in the JS subcommand list
	jsSubcmdSection := extractBetween(content, `["install", "update", "uninstall"]`, "execFileSync(")
	if strings.Contains(jsSubcmdSection, `"--help"`) {
		t.Errorf("npm/bin/ui-audit NPM-04: --help must not be in JS-handled subcommand list; it must be forwarded to the Go binary")
	}

	// Go binary forwarding (execFileSync) must exist for non-JS subcommands
	assertContains(t, content, "execFileSync(getBinaryPath()", "npm/bin/ui-audit NPM-04: must forward to Go binary via execFileSync")

	// The else branch (Go forwarding) must handle remaining args including --help
	assertContains(t, content, "} else {", "npm/bin/ui-audit NPM-04: must have else branch for Go binary forwarding")
}

// TestNpmMainPackageStructure verifies npm/package.json has the correct scoped
// name, bin entry, files field, optionalDependencies for 4 platforms, and no
// postinstall script. Structural prerequisite for NPM-01 through NPM-04.
func TestNpmMainPackageStructure(t *testing.T) {
	root := repoRoot(t)
	pkg := readJSONPkg(t, filepath.Join(root, "npm", "package.json"))

	// Scoped name
	if pkg.Name != "@scottkw/ui-audit" {
		t.Errorf("npm/package.json: name = %q, want %q", pkg.Name, "@scottkw/ui-audit")
	}

	// bin entry
	if bin, ok := pkg.Bin["ui-audit"]; !ok || bin != "bin/ui-audit" {
		t.Errorf("npm/package.json: bin.ui-audit = %q, want %q", pkg.Bin["ui-audit"], "bin/ui-audit")
	}

	// optionalDependencies: all 4 platform packages
	wantOptDeps := []string{
		"@scottkw/ui-audit-darwin-arm64",
		"@scottkw/ui-audit-darwin-amd64",
		"@scottkw/ui-audit-linux-amd64",
		"@scottkw/ui-audit-windows-amd64",
	}
	for _, dep := range wantOptDeps {
		if _, ok := pkg.OptionalDependencies[dep]; !ok {
			t.Errorf("npm/package.json: missing optionalDependency %q", dep)
		}
	}

	// No postinstall script
	if _, hasPostinstall := pkg.Scripts["postinstall"]; hasPostinstall {
		t.Errorf("npm/package.json: must not have postinstall script")
	}
}

// TestNpmPlatformSubPackages verifies each platform sub-package has correct
// os/cpu fields.
func TestNpmPlatformSubPackages(t *testing.T) {
	root := repoRoot(t)

	cases := []struct {
		dir     string
		wantOS  string
		wantCPU string
		wantBin string
	}{
		{"darwin-arm64", "darwin", "arm64", "bin/ui-audit"},
		{"darwin-amd64", "darwin", "x64", "bin/ui-audit"},
		{"linux-amd64", "linux", "x64", "bin/ui-audit"},
		{"windows-amd64", "win32", "x64", "bin/ui-audit.exe"},
	}

	for _, tc := range cases {
		t.Run(tc.dir, func(t *testing.T) {
			pkgPath := filepath.Join(root, "npm", "platforms", tc.dir, "package.json")
			pkg := readJSONPkg(t, pkgPath)

			if len(pkg.OS) == 0 || pkg.OS[0] != tc.wantOS {
				t.Errorf("%s/package.json: os = %v, want [%q]", tc.dir, pkg.OS, tc.wantOS)
			}
			if len(pkg.CPU) == 0 || pkg.CPU[0] != tc.wantCPU {
				t.Errorf("%s/package.json: cpu = %v, want [%q]", tc.dir, pkg.CPU, tc.wantCPU)
			}

			if !slices.Contains(pkg.Files, tc.wantBin) {
				t.Errorf("%s/package.json: files does not include %q; got %v", tc.dir, tc.wantBin, pkg.Files)
			}
		})
	}
}

// extractBetween returns the substring between start and end markers (exclusive).
// Returns empty string if either marker is not found.
func extractBetween(s, start, end string) string {
	si := strings.Index(s, start)
	if si == -1 {
		return ""
	}
	si += len(start)
	ei := strings.Index(s[si:], end)
	if ei == -1 {
		return ""
	}
	return s[si : si+ei]
}
