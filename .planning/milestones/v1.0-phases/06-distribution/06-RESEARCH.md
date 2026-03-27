# Phase 6: Distribution - Research

**Researched:** 2026-03-26
**Domain:** GoReleaser cross-platform binary distribution, Homebrew tap publishing, npm binary wrapper
**Confidence:** HIGH

## Summary

Phase 6 packages the Go CLI (already built in Phases 3-4) for end-user distribution via two channels: Homebrew (macOS native, `brew install`) and npm/npx (cross-platform, `npx ui-audit install`). The npm channel also serves as the skill/rule-file installer independent of the Go binary.

GoReleaser v2 is the industry standard for Go binary cross-compilation and GitHub Release automation. It handles builds for all five target platforms (macOS arm64/amd64, Linux amd64, Windows amd64), archive creation, checksums, and Homebrew cask publishing from a single `.goreleaser.yaml` file. The GitHub Actions `goreleaser-action@v7` runs it on tag push.

The npm wrapper pattern (used by esbuild, bun, and others) publishes a thin JS shim as the main package plus platform-specific sub-packages containing the actual Go binary. `npx ui-audit` resolves the correct binary at runtime. The `install`, `update`, and `uninstall` subcommands are separate CLI subcommands implemented in the JS shim — they copy skill/rule files into the target project rather than installing npm packages.

**Primary recommendation:** Use GoReleaser v2 with `homebrew_casks` (not the deprecated `brews`) for Homebrew distribution. Use the optionalDependencies pattern for npm binary wrapping. Publish as `@kenstott/ui-audit` (scoped) because the unscoped `ui-audit` name is already taken on npm by an unrelated package.

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| DIST-01 | Cross-platform binaries via GoReleaser (macOS arm64/amd64, Windows amd64, Linux amd64) | GoReleaser v2 builds section with goos/goarch matrix; CGO_ENABLED=0 for pure Go cross-compilation |
| DIST-02 | GitHub Releases with checksums and release notes | GoReleaser checksum section auto-generates checksums.txt; release section publishes to GitHub |
| DIST-03 | Homebrew tap for macOS installation (`brew install ui-audit`) | GoReleaser `homebrew_casks` section pushes cask to a separate `kenstott/homebrew-tap` repo |
| NPM-01 | npm package with `npx ui-audit install` explicit subcommand | JS shim parses argv[2] for install/update/uninstall; copies skill+rule files to CWD |
| NPM-02 | `npx ui-audit update` checks for and applies updates | Compares installed version file vs. npm registry version; re-copies if newer |
| NPM-03 | `npx ui-audit uninstall` removes installed skill/rule files | Deletes files previously written by install from CWD |
| NPM-04 | npm `bin` entry wraps Go binary for standalone CLI usage via npx | JS shim resolves platform package binary and spawns it via child_process |
</phase_requirements>

## Critical Discovery: npm Name Conflict

**The `ui-audit` name on npm is already claimed** by an unrelated package (published by `tommygeoco`, v1.0.2, MIT). This project MUST publish under a scoped name.

**Decision required (before planning):** Use `@kenstott/ui-audit` (GitHub username `kenstott`, npm org not yet created) or `@scottkw/ui-audit` (GH login `scottkw`).

Recommendation: Use `@kenstott/ui-audit` — it matches the Go module path `github.com/kenstott/ui-audit-skill`, keeping naming coherent. Platform-specific sub-packages follow the same scope: `@kenstott/ui-audit-darwin-arm64`, etc.

The Homebrew formula name is independent — `ui-audit` is valid for a private tap (`brew install kenstott/tap/ui-audit`).

## Standard Stack

### Core
| Library/Tool | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| GoReleaser | ~> v2 | Cross-platform binary builds, GitHub Releases, Homebrew cask publishing | De facto standard for Go project distribution |
| goreleaser-action | v7 | GitHub Actions integration for GoReleaser | Official action, defaults to GoReleaser v2 |
| Node.js (npm shim) | N/A (built-in modules only) | JS wrapper resolving platform binary | Zero runtime deps (fs, path, os, child_process only) |

### Supporting
| Library/Tool | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| actions/checkout | v4 | Fetch full git history (fetch-depth: 0) required by GoReleaser | Every release workflow |
| actions/setup-go | v5 | Install Go stable in CI | Before goreleaser-action |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| GoReleaser `homebrew_casks` | Manual Homebrew formula file | GoReleaser automates checksum updates and tap pushes on every release; manual requires editing Ruby on every version bump |
| optionalDependencies pattern | Single npm package with all binaries | optionalDeps installs only the needed binary (~5MB vs. ~25MB); esbuild/bun use this pattern |
| `@kenstott/ui-audit` scoped name | Alternative name like `ui-audit-cli` | Scoped name is cleaner, consistent with module path, avoids future conflicts |

**Installation (GoReleaser for development):**
```bash
brew install --cask goreleaser/tap/goreleaser
```

**Version verification:** GoReleaser v2 is current (v2.x as of early 2026). goreleaser-action@v7 defaults to `~> v2`.

## Architecture Patterns

### Files to Create

```
.goreleaser.yaml              # GoReleaser config (root of repo)
.github/
  workflows/
    release.yml               # GitHub Actions: trigger on v* tag push
npm/
  package.json               # Main npm package (@kenstott/ui-audit)
  bin/
    ui-audit                  # JS shim (no .js extension — bin entry)
  install.js                 # File copy logic for install/update/uninstall
  platforms/
    darwin-arm64/
      package.json           # os: [darwin], cpu: [arm64]
    darwin-amd64/
      package.json
    linux-amd64/
      package.json
    windows-amd64/
      package.json
homebrew-tap/                 # Separate GitHub repo: kenstott/homebrew-tap
  Casks/
    ui-audit.rb              # Auto-generated by GoReleaser — do NOT hand-edit
```

### Pattern 1: GoReleaser Cross-Platform Builds

**What:** Single `.goreleaser.yaml` defines build matrix, archives, checksums, release, and Homebrew cask all in one file.

**When to use:** Any Go CLI that needs GitHub Releases + Homebrew.

**Example:**
```yaml
# Source: https://goreleaser.com/customization/builds/go/
version: 2

before:
  hooks:
    - go mod tidy

builds:
  - id: ui-audit
    main: ./cmd/ui-audit
    binary: ui-audit
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    ignore:
      - goos: windows
        goarch: arm64
    ldflags:
      - -s -w -X main.version={{.Version}} -X main.commit={{.Commit}} -X main.date={{.Date}}

archives:
  - id: default
    formats: [tar.gz]
    name_template: >-
      {{ .ProjectName }}_
      {{- title .Os }}_
      {{- if eq .Arch "amd64" }}x86_64
      {{- else if eq .Arch "arm64" }}arm64
      {{- else }}{{ .Arch }}{{ end }}
    format_overrides:
      - goos: windows
        formats: [zip]

checksum:
  name_template: "checksums.txt"

changelog:
  sort: asc
  filters:
    exclude:
      - "^docs:"
      - "^test:"

release:
  github:
    owner: kenstott
    name: ui-audit-skill

homebrew_casks:
  - name: ui-audit
    binaries:
      - ui-audit
    description: "Three-phase UI/UX audit tool for frontend codebases"
    homepage: "https://github.com/kenstott/ui-audit-skill"
    directory: Casks
    repository:
      owner: kenstott
      name: homebrew-tap
      branch: main
      token: "{{ .Env.HOMEBREW_TAP_TOKEN }}"
    commit_msg_template: "cask update: ui-audit {{ .Tag }}"
    hooks:
      post:
        install: |
          if OS.mac?
            system_command "/usr/bin/xattr", args: ["-dr", "com.apple.quarantine", "#{staged_path}/ui-audit"]
          end
```

### Pattern 2: GitHub Actions Release Workflow

**What:** Trigger GoReleaser on semver tag push.

**Example:**
```yaml
# Source: https://goreleaser.com/ci/actions/
name: release

on:
  push:
    tags:
      - "v*"

permissions:
  contents: write

jobs:
  goreleaser:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0  # required for GoReleaser changelog

      - uses: actions/setup-go@v5
        with:
          go-version: stable

      - uses: goreleaser/goreleaser-action@v7
        with:
          version: "~> v2"
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          HOMEBREW_TAP_TOKEN: ${{ secrets.HOMEBREW_TAP_TOKEN }}
```

### Pattern 3: npm optionalDependencies Binary Wrapper

**What:** Main package (`@kenstott/ui-audit`) declares platform-specific sub-packages as optionalDependencies. npm installs only the matching one. A JS shim resolves which binary to execute.

**When to use:** Distributing any native binary via npm with per-platform selectivity.

**Main package.json:**
```json
{
  "name": "@kenstott/ui-audit",
  "version": "1.0.0",
  "description": "UI/UX audit CLI and skill installer",
  "bin": {
    "ui-audit": "bin/ui-audit"
  },
  "optionalDependencies": {
    "@kenstott/ui-audit-darwin-arm64": "1.0.0",
    "@kenstott/ui-audit-darwin-amd64": "1.0.0",
    "@kenstott/ui-audit-linux-amd64": "1.0.0",
    "@kenstott/ui-audit-windows-amd64": "1.0.0"
  },
  "engines": { "node": ">=14" }
}
```

**Platform sub-package package.json (darwin-arm64 example):**
```json
{
  "name": "@kenstott/ui-audit-darwin-arm64",
  "version": "1.0.0",
  "os": ["darwin"],
  "cpu": ["arm64"],
  "files": ["bin/ui-audit"]
}
```

**JS shim `bin/ui-audit` (no extension — must be executable):**
```javascript
#!/usr/bin/env node
// Source: https://sentry.engineering/blog/publishing-binaries-on-npm
"use strict";
const { execFileSync } = require("child_process");
const path = require("path");
const os = require("os");
const fs = require("fs");

const PLATFORMS = {
  "darwin-arm64": "@kenstott/ui-audit-darwin-arm64",
  "darwin-x64":   "@kenstott/ui-audit-darwin-amd64",
  "linux-x64":    "@kenstott/ui-audit-linux-amd64",
  "win32-x64":    "@kenstott/ui-audit-windows-amd64",
};

function getBinaryPath() {
  const key = `${os.platform()}-${os.arch()}`;
  const pkg = PLATFORMS[key];
  if (!pkg) throw new Error(`Unsupported platform: ${key}`);
  try {
    return require.resolve(`${pkg}/bin/ui-audit`);
  } catch (_) {
    // optionalDependency was not installed — fallback to bundled binary
    const ext = os.platform() === "win32" ? ".exe" : "";
    return path.join(__dirname, `ui-audit${ext}`);
  }
}

const args = process.argv.slice(2);
const subcommand = args[0];

// Skill file subcommands handled in JS — do not forward to Go binary
if (["install", "update", "uninstall"].includes(subcommand)) {
  require("../install.js")(subcommand);
} else {
  // Forward all other args to the Go binary (run, diagnose, redesign, verify, config)
  try {
    execFileSync(getBinaryPath(), args, { stdio: "inherit" });
  } catch (e) {
    process.exit(e.status ?? 1);
  }
}
```

### Pattern 4: npm install/update/uninstall Subcommands

**What:** These three subcommands copy skill and rule files into the current working directory (the user's frontend project). They are purely file-system operations implemented in the JS layer — they do not invoke the Go binary.

**install:** Copies `skills/ui-audit/SKILL.md`, `.cursor/rules/ui-audit.mdc`, `.windsurf/rules/ui-audit.md`, `AGENTS.md`, `.continue/rules/ui-audit.md` from the npm package into `cwd`. Writes a `.ui-audit/.version` file with the installed version.

**update:** Reads `.ui-audit/.version`, fetches npm registry for latest version of `@kenstott/ui-audit`, compares, and re-runs install if newer.

**uninstall:** Reads a manifest of installed files (written by install) and deletes them.

### Anti-Patterns to Avoid

- **`postinstall` npm scripts:** Explicitly out of scope per REQUIREMENTS.md. Blocked by Bun/pnpm by default and is a security anti-pattern.
- **GoReleaser `brews` section:** Deprecated since v2.10. Use `homebrew_casks` — renaming from `brews` to `homebrew_casks` is sufficient in most cases.
- **Windows arm64 target:** GoReleaser requires explicit ignore for `windows/arm64` — this platform combination is not in the DIST-01 requirements and must be excluded with an `ignore` entry, otherwise the build matrix silently fails or produces an untested artifact.
- **Global `cursorrules` file:** Already marked out of scope in REQUIREMENTS.md (deprecated in Cursor 2025).
- **Hand-editing the Homebrew cask Ruby file:** GoReleaser auto-generates `Casks/ui-audit.rb` on every release; any manual edits will be overwritten.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Cross-platform binary compilation | Custom Makefile with GOOS/GOARCH loops | GoReleaser | Archive naming, GitHub Release upload, Homebrew cask all automated |
| Checksums file | sha256sum shell script | GoReleaser `checksum` section | Handles all archives, correct format for Homebrew verification |
| Homebrew formula/cask file | Hand-written Ruby | GoReleaser `homebrew_casks` | Auto-updates SHA256 on every release tag |
| npm platform package resolution | Custom `os.platform()` detection script | Standard optionalDependencies with `os`/`cpu` fields | npm resolves this natively; optionalDependencies is what esbuild and bun use |

**Key insight:** GoReleaser's value is not just cross-compilation — it's that the Homebrew cask SHA256 is injected automatically from the built archive, eliminating the manual "update formula after release" step that almost every hand-rolled Homebrew setup gets wrong.

## Common Pitfalls

### Pitfall 1: GITHUB_TOKEN Cannot Push to a Foreign Repo

**What goes wrong:** GoReleaser fails to push the cask update to `kenstott/homebrew-tap` with "Resource not accessible by integration."

**Why it happens:** `GITHUB_TOKEN` in a GitHub Actions workflow is scoped to the repository running the workflow. The Homebrew tap is a separate repository.

**How to avoid:** Create a Personal Access Token (PAT) with `contents: write` on `kenstott/homebrew-tap`. Store as `HOMEBREW_TAP_TOKEN` secret in `kenstott/ui-audit-skill`. Pass as `token: "{{ .Env.HOMEBREW_TAP_TOKEN }}"` in `homebrew_casks.repository`.

**Warning signs:** GoReleaser succeeds for builds/archives but logs "skipping Homebrew cask publish."

### Pitfall 2: npm Name `ui-audit` Already Taken

**What goes wrong:** `npm publish` fails with 403 "You do not have permission to publish ui-audit."

**Why it happens:** `ui-audit@1.0.2` is already published by `tommygeoco` (an unrelated AI skill tool, MIT license).

**How to avoid:** Publish under `@kenstott/ui-audit` (scoped). All four platform sub-packages also use the `@kenstott/` scope.

**Warning signs:** Running `npm view ui-audit` shows a foreign package.

### Pitfall 3: `goreleaser.yaml` `brews` vs `homebrew_casks`

**What goes wrong:** Using the deprecated `brews` key triggers a deprecation warning; in a future v3 it will break.

**Why it happens:** GoReleaser v2.10 (2025) deprecated `brews` in favor of `homebrew_casks` because Homebrew casks (not formulas) are the correct mechanism for pre-compiled binaries.

**How to avoid:** Use `homebrew_casks:` from the start. Migration from `brews` to `homebrew_casks` is trivial (rename the key) but the directory defaults differ (`Casks/` vs `Formula/`).

**Warning signs:** GoReleaser emits `WARN brews is deprecated, use homebrew_casks instead`.

### Pitfall 4: `fetch-depth: 0` Missing in GitHub Actions

**What goes wrong:** GoReleaser fails with "could not get previous tag" or changelog generation is empty.

**Why it happens:** GoReleaser walks git history to generate changelogs and determine the previous tag. Shallow clones (the default for `actions/checkout`) lack this history.

**How to avoid:** Always set `fetch-depth: 0` in the `actions/checkout@v4` step.

### Pitfall 5: Windows arm64 Build Failure

**What goes wrong:** GoReleaser silently builds for `windows/arm64` (outside phase requirements) and either succeeds with an untested binary or fails mid-release.

**Why it happens:** The default goarch list includes arm64, which combined with `windows` is not in the phase requirements (only Windows amd64 is required).

**How to avoid:** Add an explicit `ignore` entry in the `builds` section:
```yaml
ignore:
  - goos: windows
    goarch: arm64
```

### Pitfall 6: JS Shim Missing Execute Permission

**What goes wrong:** `npx @kenstott/ui-audit` fails with "Permission denied" on macOS/Linux.

**Why it happens:** npm preserves file permissions from the published tarball, but if the shim is created without `chmod +x`, it won't be executable.

**How to avoid:** `chmod +x npm/bin/ui-audit` before `npm publish`. The `bin` entry in `package.json` does NOT automatically set permissions.

### Pitfall 7: No `version` Package Variable for ldflags Injection

**What goes wrong:** `ui-audit --version` shows nothing or an empty string even though ldflags are configured.

**Why it happens:** GoReleaser injects version via `-X main.version={{.Version}}` but `main.version` must be a `var version string` (unexported, lowercase) in the `main` package. The current `cmd/ui-audit/main.go` has no such variable.

**How to avoid:** Add `var version = "dev"` (and commit/date) to `cmd/ui-audit/main.go`. Wire it into the Cobra root command with `rootCmd.Version = version`.

## Code Examples

### Minimal Functional `.goreleaser.yaml`

```yaml
# Source: https://goreleaser.com/customization/builds/go/
# Source: https://goreleaser.com/customization/homebrew_casks/
version: 2

before:
  hooks:
    - go mod tidy

builds:
  - id: ui-audit
    main: ./cmd/ui-audit
    binary: ui-audit
    env:
      - CGO_ENABLED=0
    goos: [linux, darwin, windows]
    goarch: [amd64, arm64]
    ignore:
      - { goos: windows, goarch: arm64 }
    ldflags:
      - -s -w
        -X github.com/kenstott/ui-audit-skill/internal/cmd.Version={{.Version}}

archives:
  - formats: [tar.gz]
    name_template: "{{ .ProjectName }}_{{ title .Os }}_{{ if eq .Arch \"amd64\" }}x86_64{{ else }}{{ .Arch }}{{ end }}"
    format_overrides:
      - goos: windows
        formats: [zip]

checksum:
  name_template: "checksums.txt"

release:
  github:
    owner: kenstott
    name: ui-audit-skill

homebrew_casks:
  - name: ui-audit
    description: "Three-phase UI/UX audit tool for frontend codebases"
    homepage: "https://github.com/kenstott/ui-audit-skill"
    directory: Casks
    repository:
      owner: kenstott
      name: homebrew-tap
      token: "{{ .Env.HOMEBREW_TAP_TOKEN }}"
    hooks:
      post:
        install: |
          if OS.mac?
            system_command "/usr/bin/xattr", args: ["-dr", "com.apple.quarantine", "#{staged_path}/ui-audit"]
          end
```

### Version Variable in main.go

```go
// Add to cmd/ui-audit/main.go — injected by GoReleaser ldflags
var (
    version = "dev"
    commit  = "none"
    date    = "unknown"
)
```

Wire into Cobra in `internal/cmd/root.go`:
```go
rootCmd.Version = version  // enables --version flag automatically
```

Then ldflags target:
```
-X github.com/kenstott/ui-audit-skill/internal/cmd.Version={{.Version}}
```
(Note: must export `Version` if set from another package, or use `main.version` if set in `main.go`.)

### npm `install.js` Subcommand Skeleton

```javascript
// npm/install.js — handles install, update, uninstall
"use strict";
const fs = require("fs");
const path = require("path");

const PKG_VERSION = require("./package.json").version;

// Files to install: [sourceRelativePath, destRelativePath]
const SKILL_FILES = [
  ["skills/ui-audit/SKILL.md",        "skills/ui-audit/SKILL.md"],
  [".cursor/rules/ui-audit.mdc",      ".cursor/rules/ui-audit.mdc"],
  [".windsurf/rules/ui-audit.md",     ".windsurf/rules/ui-audit.md"],
  ["AGENTS.md",                        "AGENTS.md"],
  [".continue/rules/ui-audit.md",     ".continue/rules/ui-audit.md"],
];

const VERSION_FILE = path.join(process.cwd(), ".ui-audit", ".version");

function doInstall() {
  // copy each file from npm package root to cwd, creating dirs as needed
}

function doUpdate() {
  // read VERSION_FILE, fetch npm registry for latest version, compare, call doInstall if newer
}

function doUninstall() {
  // read manifest, delete each installed file
}

module.exports = function(subcommand) {
  if (subcommand === "install") doInstall();
  else if (subcommand === "update") doUpdate();
  else if (subcommand === "uninstall") doUninstall();
};
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| GoReleaser `brews` section | `homebrew_casks` | GoReleaser v2.10 (2025) | Aligns with Homebrew's own distinction: formulas build from source, casks distribute pre-built binaries |
| GPG-signed checksums | SHA256 checksums.txt (keyless optional) | 2023-2024 | SHA256 checksums are the common case; Cosign keyless signing is opt-in for high-security projects |
| Single npm package with all binaries | optionalDependencies with per-platform packages | 2020+ (esbuild pattern) | Install size reduced to one binary (~5MB) instead of all platforms |

**Deprecated/outdated:**
- `brews` goreleaser key: deprecated v2.10, will be removed in v3.
- `postinstall` npm scripts: security anti-pattern blocked by Bun/pnpm by default — already excluded from requirements.

## Open Questions

1. **npm scope: `@kenstott` or `@scottkw`?**
   - What we know: GitHub login is `scottkw`, but Go module path uses `kenstott`. Both scopes are unclaimed on npm.
   - What's unclear: Which GitHub username corresponds to a npm org the owner can create.
   - Recommendation: Use `@kenstott/ui-audit` for consistency with the Go module path. Create the npm org `kenstott` before publishing.

2. **`Version` variable injection: main package vs. internal/cmd package**
   - What we know: GoReleaser injects via `-X <importpath>.<VarName>`. The current `main.go` is minimal; `internal/cmd` is where Cobra lives.
   - What's unclear: Whether to add `var Version string` to `internal/cmd` (exported, set from goreleaser) or to `main.go` (private, set and passed to Cobra at startup).
   - Recommendation: Add `var Version = "dev"` to `cmd/ui-audit/main.go` and pass it to Cobra via `cmd.SetVersion(version)` function added to `internal/cmd`. This keeps `internal/cmd` testable without version concerns.

3. **Homebrew tap repository: create now or in Wave 0?**
   - What we know: GoReleaser cannot push to `kenstott/homebrew-tap` if it doesn't exist. The repo must be public for `brew tap kenstott/tap` to work.
   - What's unclear: Whether the repo exists already.
   - Recommendation: Plan a Wave 0 task to create `kenstott/homebrew-tap` as a public empty repository (via `gh repo create`).

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| goreleaser | DIST-01, DIST-02, DIST-03 | No | — | Install: `brew install --cask goreleaser/tap/goreleaser` — required, no fallback |
| gh (GitHub CLI) | Repo creation, release verification | Yes | 2.88.1 | — |
| node | NPM-01 through NPM-04 | Yes | v20.19.3 | — |
| npm | npm publish | Yes | 11.12.0 | — |
| Go | Build verification | Yes | go1.26.1 darwin/arm64 | — |

**Missing dependencies with no fallback:**
- `goreleaser`: Required to test `.goreleaser.yaml` locally before pushing. Install with `brew install --cask goreleaser/tap/goreleaser`. Wave 0 should include a task to install this in the dev environment.

**Missing dependencies with fallback:**
- None.

**Note on `ui-audit` unscoped npm name:** The name `ui-audit` is taken on npm by an unrelated package (v1.0.2, published by `tommygeoco`). This is a hard blocker for unscoped publishing — resolved by using `@kenstott/ui-audit`.

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go `testing` package (existing from Phases 3-4) |
| Config file | None (standard `go test ./...`) |
| Quick run command | `go test ./... -run TestVersion -v` |
| Full suite command | `go test ./...` |

For npm shim: manual `node npm/bin/ui-audit install` tests in a temp directory.

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| DIST-01 | goreleaser builds all 4 platform binaries | smoke | `goreleaser build --snapshot --clean` | ❌ Wave 0 |
| DIST-02 | checksums.txt present in release artifacts | smoke | `goreleaser release --snapshot --clean` | ❌ Wave 0 |
| DIST-03 | Homebrew cask Ruby file generated | smoke | `goreleaser release --snapshot --skip=publish` | ❌ Wave 0 |
| NPM-01 | `npx @kenstott/ui-audit install` copies skill files to CWD | integration | `node npm/bin/ui-audit install` in temp dir | ❌ Wave 0 |
| NPM-02 | `npx @kenstott/ui-audit update` detects newer version | integration | `node npm/bin/ui-audit update` with mocked registry | ❌ Wave 0 |
| NPM-03 | `npx @kenstott/ui-audit uninstall` removes all installed files | integration | `node npm/bin/ui-audit uninstall` in temp dir | ❌ Wave 0 |
| NPM-04 | `npx @kenstott/ui-audit run` forwards args to Go binary | smoke | `node npm/bin/ui-audit --help` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./...`
- **Per wave merge:** `go test ./...` + `goreleaser build --snapshot --clean`
- **Phase gate:** All smoke tests green + manual `brew install` verification

### Wave 0 Gaps

- [ ] `goreleaser` CLI installed in dev environment
- [ ] `kenstott/homebrew-tap` public GitHub repo created
- [ ] `HOMEBREW_TAP_TOKEN` PAT created and stored as repo secret
- [ ] npm org `kenstott` created (or confirm existing)
- [ ] `npm login` authenticated for `@kenstott` scope
- [ ] `var Version = "dev"` added to `cmd/ui-audit/main.go`

## Sources

### Primary (HIGH confidence)

- [GoReleaser official docs — Homebrew Casks](https://goreleaser.com/customization/homebrew_casks/) — current configuration syntax, all fields
- [GoReleaser official docs — Go builds](https://goreleaser.com/customization/builds/go/) — builds section configuration
- [GoReleaser official docs — GitHub Actions](https://goreleaser.com/ci/actions/) — release.yml workflow
- [GoReleaser v2.10 announcement](https://goreleaser.com/blog/goreleaser-v2.10/) — confirms `brews` deprecation
- [Sentry Engineering: Publishing binaries on npm](https://sentry.engineering/blog/publishing-binaries-on-npm) — optionalDependencies pattern with code examples

### Secondary (MEDIUM confidence)

- [npm view ui-audit (live)](https://www.npmjs.com/package/ui-audit) — verified name conflict directly against npm registry
- [GoReleaser resource-not-accessible error](https://goreleaser.com/resources/errors/resource-not-accessible-by-integration/) — GITHUB_TOKEN cross-repo limitation confirmed

### Tertiary (LOW confidence)

- Multiple community blog posts on goreleaser + homebrew patterns — consistent with official docs

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — GoReleaser official docs confirmed via WebFetch; npm name conflict verified live
- Architecture: HIGH — patterns drawn from official GoReleaser docs and Sentry engineering post
- Pitfalls: HIGH — most pitfalls sourced from official GoReleaser error documentation or live verification

**Research date:** 2026-03-26
**Valid until:** 2026-06-26 (GoReleaser moves fast; verify `homebrew_casks` syntax if >90 days old)
