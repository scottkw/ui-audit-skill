# Phase 3: Go CLI Foundation — Research

**Researched:** 2026-03-26
**Domain:** Go CLI with Cobra, config file management, framework detection via filesystem markers
**Confidence:** HIGH

---

## Summary

Phase 3 builds the structural skeleton of the `ui-audit` Go CLI: a Cobra command tree, first-run API key prompt with persistent storage, env var override, and filesystem-based framework detection. No network calls are made in this phase — the Claude API integration is Phase 4. The goal is that `ui-audit config get` works end-to-end and all subcommand stubs are navigable via `--help`.

The stack is minimal: Cobra v1.10.2 for command routing, `golang.org/x/term` for non-echoing API key input, and pure stdlib (`os`, `encoding/json`, `path/filepath`) for config file I/O. Viper is explicitly not needed for this phase — the config file holds a single key and a custom JSON/plain-text reader is simpler, lighter, and avoids pulling in a large dependency before Phase 4 has any use for it.

Framework detection is a pure filesystem stat walk: check for well-known marker files in the working directory and its subdirectories. The detection logic is also the only piece of Phase 3 that will be directly reused in Phase 4 (the audit orchestration reads the detected framework to scope its prompt). Encoding it as a named `Detect(dir string) DetectionResult` function from the start makes Phase 4 trivial to wire up.

**Primary recommendation:** Build in this order: (1) Cobra command tree stubs with --help, (2) config package with read/write/env-override, (3) framework detection function, (4) `config get` wiring that ties them together. Each step is independently testable before the next is started.

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| CLI-01 | Go CLI binary with Cobra command tree (run, diagnose, redesign, verify, config subcommands) | Cobra v1.10.2 `AddCommand` pattern; `cmd/` directory per Go conventions. Stubs with `RunE` that return `nil` suffice for this phase. |
| CLI-02 | First-run interactive prompt saves API key to `~/.ui-audit/config` with 0600 permissions | `golang.org/x/term` `ReadPassword` for no-echo input; `os.WriteFile` with `0600` perm; `os.MkdirAll` for `~/.ui-audit/`. Triggered in `PersistentPreRunE` on root command. |
| CLI-03 | `ANTHROPIC_API_KEY` env var overrides config file when set | `os.Getenv("ANTHROPIC_API_KEY")` checked before config file read in the config package's `ResolveAPIKey()` function. |
| CLI-04 | Framework auto-detection (React, Vue, Wails, Tauri, Electron, Flutter, SwiftUI, plain HTML) | Pure filesystem marker checks via `os.Stat` / `filepath.Walk`. Marker files documented in SKILL.md Phase 1 section. |
</phase_requirements>

---

## Project Constraints (from CLAUDE.md)

- **Go** is the specified language for CLI; use `go fmt`, `golangci-lint`, context-aware functions where applicable
- Module path is `github.com/kenstott/ui-audit-skill` (established in Phase 2, confirmed in `go.mod`)
- No global package installs; all Go tooling operates within module
- **pnpm** preferred for Node work (not applicable to this phase)
- Virtual environments for Python (not applicable to this phase)
- GSD workflow enforcement: use `/gsd:execute-phase` for all planned work

---

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/spf13/cobra` | v1.10.2 | Command tree, --help generation, subcommand routing | Industry standard for Go CLIs; used by kubectl, gh, hugo. Verified via proxy.golang.org 2026-03-26 |
| `golang.org/x/term` | v0.41.0 | Read API key without echoing to terminal | Only stdlib-aligned solution for cross-platform no-echo input. Verified via proxy.golang.org 2026-03-26 |
| Go stdlib (`os`, `encoding/json`, `path/filepath`, `fmt`) | 1.26.1 | Config file I/O, path expansion, JSON encode/decode | No external dependency needed for a single-key JSON config file |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/spf13/pflag` | v1.0.10 | POSIX flags (pulled in transitively by Cobra) | No direct use needed; Cobra wraps it |

### Not Needed in This Phase

| Library | Why Excluded |
|---------|-------------|
| `github.com/spf13/viper` | Overkill for a single-key config. Adds ~500KB of transitive deps. Phase 4 can add it if multi-source config complexity grows — but only if needed. |
| `anthropic-sdk-go` | Phase 4. Not imported until streaming API integration. |

**Installation:**

```bash
cd /path/to/ui-audit-skill
go get github.com/spf13/cobra@v1.10.2
go get golang.org/x/term@v0.41.0
```

**Version verification (run before writing the plan):**

```bash
curl -s "https://proxy.golang.org/github.com/spf13/cobra/@latest"
# {"Version":"v1.10.2","Time":"2025-12-03T23:51:15Z",...}
curl -s "https://proxy.golang.org/golang.org/x/term/@latest"
# {"Version":"v0.41.0","Time":"2026-03-10T01:43:14Z",...}
```

Both versions confirmed current as of 2026-03-26.

---

## Architecture Patterns

### Recommended Project Structure

```
ui-audit-skill/
├── go.mod                       # existing — add cobra + term deps
├── go.sum                       # auto-generated
├── cmd/
│   └── ui-audit/
│       └── main.go              # NEW — entry point, calls Execute()
├── internal/
│   ├── report/
│   │   └── schema.go            # existing — Phase 2
│   ├── config/
│   │   ├── config.go            # NEW — read/write ~/.ui-audit/config, ResolveAPIKey()
│   │   └── config_test.go       # NEW — unit tests with temp dirs
│   └── detect/
│       ├── detect.go            # NEW — DetectionResult, Detect(dir) function
│       └── detect_test.go       # NEW — table-driven tests using testdata/fixtures
├── testdata/
│   ├── diagnosis.md             # existing — Phase 2
│   ├── redesign.md              # existing — Phase 2
│   ├── verification.md          # existing — Phase 2
│   ├── summary.md               # existing — Phase 2
│   └── frameworks/              # NEW — synthetic project directories for detect tests
│       ├── react/package.json
│       ├── vue/package.json
│       ├── electron/package.json + main.js
│       ├── tauri/tauri.conf.json
│       ├── flutter/pubspec.yaml
│       ├── swiftui/App.xcodeproj/.gitkeep
│       └── plain-html/index.html
└── internal/report/
    └── schema_test.go           # existing — Phase 2
```

### Pattern 1: Cobra Command Tree with Stubs

**What:** Root command plus five subcommands. Only `config get` has real logic in Phase 3. All others have `RunE` stubs that print "not yet implemented" and return nil (or are left as command groups with no `RunE`, which auto-generates usage text).

**When to use:** Building the skeleton first, before logic, means `--help` works from day one and the planner can verify CLI-01 independently of CLI-02 through CLI-04.

**Example:**

```go
// Source: cmd/ui-audit/main.go
package main

import (
    "github.com/kenstott/ui-audit-skill/internal/cmd"
    "os"
)

func main() {
    if err := cmd.Execute(); err != nil {
        os.Exit(1)
    }
}
```

```go
// Source: internal/cmd/root.go (or cmd/ui-audit/root.go)
package cmd

import (
    "github.com/spf13/cobra"
    "github.com/kenstott/ui-audit-skill/internal/config"
)

var rootCmd = &cobra.Command{
    Use:   "ui-audit",
    Short: "UI/UX audit tool — diagnose, redesign, verify",
    Long:  "Runs a structured three-phase UI/UX audit against any frontend codebase.",
    PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
        // Skip API key check for config subcommand and help
        if cmd.Name() == "get" || cmd.Name() == "help" {
            return nil
        }
        _, err := config.ResolveAPIKey()
        return err
    },
}

func Execute() error {
    return rootCmd.Execute()
}

func init() {
    rootCmd.AddCommand(runCmd, diagnoseCmd, redesignCmd, verifyCmd, configCmd)
}
```

### Pattern 2: Config Package — ResolveAPIKey()

**What:** Single function that checks env var first, then reads from `~/.ui-audit/config`. If neither exists and the calling context is interactive (TTY), prompts the user and saves the key.

**When to use:** Called from `PersistentPreRunE` on any audit command (run, diagnose, redesign, verify). Not called for `config` subcommand itself (bootstrapping problem).

**Config file format (JSON — simple, no external dep):**

```json
{"api_key": "sk-ant-api03-..."}
```

**Example:**

```go
// Source: internal/config/config.go
package config

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"

    "golang.org/x/term"
)

const configDir  = ".ui-audit"
const configFile = "config"

type Config struct {
    APIKey string `json:"api_key"`
}

// ResolveAPIKey returns the API key from env var or config file.
// If neither exists and stdin is a terminal, prompts interactively and saves.
func ResolveAPIKey() (string, error) {
    // CLI-03: env var always wins
    if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
        return key, nil
    }
    // Try config file
    cfg, err := load()
    if err == nil && cfg.APIKey != "" {
        return cfg.APIKey, nil
    }
    // CLI-02: interactive prompt
    if !term.IsTerminal(int(os.Stdin.Fd())) {
        return "", fmt.Errorf("ANTHROPIC_API_KEY not set and no config file found; set the env var or run ui-audit config set")
    }
    fmt.Print("Enter Anthropic API key: ")
    raw, err := term.ReadPassword(int(os.Stdin.Fd()))
    fmt.Println()
    if err != nil {
        return "", fmt.Errorf("reading API key: %w", err)
    }
    key := string(raw)
    if err := Save(key); err != nil {
        return "", fmt.Errorf("saving API key: %w", err)
    }
    return key, nil
}

// Save writes the API key to ~/.ui-audit/config with 0600 permissions.
func Save(apiKey string) error {
    dir := filepath.Join(os.Getenv("HOME"), configDir)
    if err := os.MkdirAll(dir, 0700); err != nil {
        return err
    }
    cfg := Config{APIKey: apiKey}
    data, _ := json.MarshalIndent(cfg, "", "  ")
    return os.WriteFile(filepath.Join(dir, configFile), data, 0600)
}

func load() (Config, error) {
    path := filepath.Join(os.Getenv("HOME"), configDir, configFile)
    data, err := os.ReadFile(path)
    if err != nil {
        return Config{}, err
    }
    var cfg Config
    return cfg, json.Unmarshal(data, &cfg)
}
```

### Pattern 3: Framework Detection

**What:** Stat-based detection. Check for presence of well-known files in the target directory. Return a `DetectionResult` struct with the detected framework name and confidence. For `package.json` projects, read the file and inspect `dependencies` keys to distinguish React vs Vue vs Electron vs plain Node.

**When to use:** Called from `config get` (display) and from Phase 4 audit orchestration (scoping the prompt).

**Marker file mapping (from SKILL.md Phase 1):**

| Marker | Framework |
|--------|-----------|
| `package.json` with `react` in deps | React |
| `package.json` with `vue` in deps | Vue |
| `package.json` with `electron` in deps | Electron |
| `tauri.conf.json` | Tauri |
| `wails.json` OR `go.mod` with `wails.io/v2` | Wails |
| `pubspec.yaml` | Flutter |
| `*.xcodeproj` directory at root | SwiftUI |
| `index.html` at root, no package.json | Plain HTML |
| None of the above | Unknown |

**Example:**

```go
// Source: internal/detect/detect.go
package detect

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
)

type Framework string

const (
    React     Framework = "React"
    Vue       Framework = "Vue"
    Electron  Framework = "Electron"
    Tauri     Framework = "Tauri"
    Wails     Framework = "Wails"
    Flutter   Framework = "Flutter"
    SwiftUI   Framework = "SwiftUI"
    PlainHTML Framework = "Plain HTML"
    Unknown   Framework = "Unknown"
)

type DetectionResult struct {
    Framework Framework
    Markers   []string // which files triggered the detection
}

// Detect inspects dir and returns the detected UI framework.
func Detect(dir string) DetectionResult {
    // Tauri
    if exists(dir, "tauri.conf.json") || exists(dir, "src-tauri/tauri.conf.json") {
        return DetectionResult{Framework: Tauri, Markers: []string{"tauri.conf.json"}}
    }
    // Wails
    if exists(dir, "wails.json") {
        return DetectionResult{Framework: Wails, Markers: []string{"wails.json"}}
    }
    // Flutter
    if exists(dir, "pubspec.yaml") {
        return DetectionResult{Framework: Flutter, Markers: []string{"pubspec.yaml"}}
    }
    // SwiftUI — check for *.xcodeproj directory
    if xcodeproj := findXcodeproj(dir); xcodeproj != "" {
        return DetectionResult{Framework: SwiftUI, Markers: []string{xcodeproj}}
    }
    // Node/web — read package.json to discriminate
    if pkgJSON, err := readPackageJSON(dir); err == nil {
        if hasDep(pkgJSON, "electron") {
            return DetectionResult{Framework: Electron, Markers: []string{"package.json"}}
        }
        if hasDep(pkgJSON, "react") || hasDep(pkgJSON, "react-dom") {
            return DetectionResult{Framework: React, Markers: []string{"package.json"}}
        }
        if hasDep(pkgJSON, "vue") {
            return DetectionResult{Framework: Vue, Markers: []string{"package.json"}}
        }
    }
    // Plain HTML fallback
    if exists(dir, "index.html") {
        return DetectionResult{Framework: PlainHTML, Markers: []string{"index.html"}}
    }
    return DetectionResult{Framework: Unknown}
}
```

### Pattern 4: config get Output (masking the key)

**What:** Show last 4 chars of API key, mask the rest with `****`. Show detection result for the current directory.

**Example output:**

```
API key: ****...abcd  (from config file at ~/.ui-audit/config)
Framework: React
Markers: package.json
```

### Anti-Patterns to Avoid

- **Prompting for API key in `config` subcommand's `PersistentPreRunE`:** The `config set` command IS the mechanism for saving a key — if you also require a key before running it, you have a bootstrapping deadlock. Exclude `config` subcommands from the API key gate.
- **Using `os.UserHomeDir()` vs `os.Getenv("HOME")`:** On Windows, `HOME` may not be set. Use `os.UserHomeDir()` which works cross-platform. (Phase 6 will need this; Phase 3 should already be correct.)
- **Returning a single string from Detect():** Returning a typed `DetectionResult` struct future-proofs Phase 4 where multiple frameworks in a monorepo need to be handled. Don't collapse this to `string` now.
- **Walking the entire directory tree for framework detection:** Only check the project root and one level deep. Walking a large repo looking for `pubspec.yaml` is slow and fragile. Anchor detection at known paths.
- **Hardcoding `~` in paths:** `~` is shell shorthand, not valid in Go's `os.ReadFile`. Always use `os.UserHomeDir()` or `filepath.Join(os.UserHomeDir(), ...)`.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| --help generation | Custom usage text printer | Cobra's auto-generated help | Cobra generates correct POSIX help, including subcommand trees, automatically |
| No-echo password input | `\b` backspace trick or raw terminal mode | `golang.org/x/term` `ReadPassword` | Cross-platform raw terminal handling is extremely platform-specific; term handles Windows/Unix correctly |
| Config file format | Custom `KEY=VALUE` parser | `encoding/json` with a Config struct | JSON is stdlib, typed, and extensible. Custom parsers introduce subtle parsing bugs |
| Command routing | Manual `switch os.Args[1]` | Cobra `AddCommand` | Cobra handles `--help`, suggestions, flag inheritance, and error formatting for free |

**Key insight:** The only real logic in Phase 3 is framework detection and the prompt-save flow. Everything else is Cobra scaffolding. Invest in the detect package — it will be called many more times in Phase 4.

---

## Common Pitfalls

### Pitfall 1: PersistentPreRunE Override Problem

**What goes wrong:** If a child command (e.g., `config get`) defines its own `PersistentPreRunE`, it silently overrides the parent's `PersistentPreRunE`. The API key gate stops running for that subtree.

**Why it happens:** Cobra's `PersistentPreRunE` is NOT additive by default. A child that defines it replaces the parent's entirely.

**How to avoid:** Don't define `PersistentPreRunE` on child commands. Put shared logic only on the root. For commands that must skip the gate (config subcommands), use a name-based check inside the root's `PersistentPreRunE`.

**Warning signs:** `ui-audit config set` asks for an API key before you can set one.

### Pitfall 2: `os.Getenv("HOME")` is Empty on Some Systems

**What goes wrong:** `os.Getenv("HOME")` returns `""` on Windows (uses `USERPROFILE`) and on some locked-down Linux environments. Config file write silently fails or writes to `/.ui-audit/config`.

**Why it happens:** `HOME` is a Unix convention. Windows uses `USERPROFILE`.

**How to avoid:** Use `os.UserHomeDir()` which calls the correct platform API on all three OS families. Example: `home, err := os.UserHomeDir(); if err != nil { return err }`.

**Warning signs:** Config file appears at the filesystem root, or `WriteFile` fails with "no such file" on Windows.

### Pitfall 3: package.json Dependency Check is Case-Sensitive

**What goes wrong:** A project that has `"React"` (capitalized) in `dependencies` is not detected as React.

**Why it happens:** JSON keys and npm package names are lowercase, but library names can vary in the wild. Conversely, being case-insensitive introduces false positives.

**How to avoid:** Check lowercase keys — npm package names are always lowercase (`react`, `vue`, `electron`). The package name in `dependencies` is always the npm package name.

**Warning signs:** Detection tests pass but a real project with an unusual `package.json` structure isn't detected.

### Pitfall 4: Overwriting Config File Permissions on Subsequent Writes

**What goes wrong:** On the second `ui-audit config set` call, the file already exists. `os.WriteFile` creates a new file with the given permissions, but if the file exists it may not change permissions — behavior is OS-dependent.

**Why it happens:** On Unix, `os.WriteFile` on an existing file truncates and writes but does NOT change permissions. So if the file was originally created with `0644`, `os.WriteFile(..., 0600)` on the second write doesn't fix it.

**How to avoid:** After writing, explicitly call `os.Chmod(path, 0600)` to enforce permissions regardless of prior state.

**Warning signs:** `ls -la ~/.ui-audit/config` shows `0644` after the second write.

### Pitfall 5: Framework Detection Binary Missing `config get` Shows Unknown

**What goes wrong:** `Detect()` is called with the wrong directory — the binary's install directory instead of the user's current working directory.

**Why it happens:** `os.Getwd()` returns the directory where the binary is invoked, not where it lives. If the command passes a hardcoded path instead of `os.Getwd()`, detection fails.

**How to avoid:** `config get` should call `Detect(dir)` where `dir` is obtained from `os.Getwd()` at command invocation time, not from any hardcoded or package-level variable.

---

## Code Examples

### Building and running the CLI

```bash
# Source: standard Go build
go build -o ui-audit ./cmd/ui-audit/
./ui-audit --help
./ui-audit config get
ANTHROPIC_API_KEY=sk-test ./ui-audit config get
```

### Table-driven framework detection test

```go
// Source: internal/detect/detect_test.go
func TestDetect(t *testing.T) {
    cases := []struct {
        name      string
        fixture   string // relative path under testdata/frameworks/
        want      Framework
    }{
        {"react",     "react",     React},
        {"vue",       "vue",       Vue},
        {"electron",  "electron",  Electron},
        {"tauri",     "tauri",     Tauri},
        {"flutter",   "flutter",   Flutter},
        {"swiftui",   "swiftui",   SwiftUI},
        {"plainhtml", "plain-html", PlainHTML},
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            dir := filepath.Join("../../testdata/frameworks", tc.fixture)
            got := Detect(dir)
            if got.Framework != tc.want {
                t.Errorf("Detect(%q) = %v, want %v", tc.fixture, got.Framework, tc.want)
            }
        })
    }
}
```

### Config read/write test using temp directory

```go
// Source: internal/config/config_test.go
func TestSaveAndLoad(t *testing.T) {
    tmp := t.TempDir()
    t.Setenv("HOME", tmp)  // redirect ~/.ui-audit/ to temp dir

    if err := Save("sk-ant-test-key"); err != nil {
        t.Fatalf("Save: %v", err)
    }
    key, err := ResolveAPIKey()  // env var not set, reads file
    if err != nil {
        t.Fatalf("ResolveAPIKey: %v", err)
    }
    if key != "sk-ant-test-key" {
        t.Errorf("got %q, want sk-ant-test-key", key)
    }
}

func TestEnvVarOverride(t *testing.T) {
    t.Setenv("ANTHROPIC_API_KEY", "sk-env-key")
    key, err := ResolveAPIKey()
    if err != nil {
        t.Fatalf("ResolveAPIKey: %v", err)
    }
    if key != "sk-env-key" {
        t.Errorf("got %q, want sk-env-key", key)
    }
}
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Manual `os.Args` parsing | Cobra command tree | Cobra established ~2015; v1.10.2 Dec 2025 | Free --help, subcommands, error handling |
| `syscall.Read` for password input | `golang.org/x/term.ReadPassword` | x/term package established 2021 | Cross-platform, no raw terminal setup needed |
| INI/plain text config | JSON config struct | JSON stdlib since Go 1.0 | Typed, extensible, no custom parser |
| Viper for all config | Viper only when needed | Community awareness 2023+ | Cobra + stdlib is sufficient for single-key config |

---

## Open Questions

1. **Should `config set` be a subcommand or should first-run auto-prompt be the only write path?**
   - What we know: Requirements specify first-run prompt + env var override. `config get` is explicitly required.
   - What's unclear: Whether a `config set` subcommand is expected (it makes sense but isn't in the success criteria).
   - Recommendation: Add `config set <key>` as a stub in Phase 3 (it's part of good CLI hygiene and trivially implemented). Wire it to `config.Save()`. The success criteria only test `config get`, so `set` can be minimal.

2. **Wails detection: `go.mod` scan vs `wails.json` presence**
   - What we know: SKILL.md mentions both `wails.json` and `go.mod` with Wails as markers. The requirements list (CLI-04) does NOT include Wails — it lists React, Vue, Electron, Tauri, Flutter, SwiftUI, plain HTML.
   - What's unclear: Is Wails in scope for Phase 3 or is it just in the SKILL.md description?
   - Recommendation: Implement Wails detection (it's one extra `os.Stat` call) since it appears in SKILL.md and REQUIREMENTS.md CLI-04 description says "React, Vue, Wails, Tauri, Electron, Flutter, SwiftUI, plain HTML". The phase success criteria omit it — treat as bonus. Don't let it block the phase gate.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | All CLI compilation | Yes | 1.26.1 darwin/arm64 | — |
| github.com/spf13/cobra | CLI command tree | Not yet in go.mod | v1.10.2 (current) | — |
| golang.org/x/term | No-echo password input | Not yet in go.mod | v0.41.0 (current) | — |

No missing dependencies with no fallback. Both libraries are available via the Go module proxy and will be fetched on `go get`.

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` package |
| Config file | none — standard `go test` invocation |
| Quick run command | `go test ./internal/config/... ./internal/detect/...` |
| Full suite command | `go test ./...` |

### Phase Requirements to Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|--------------|
| CLI-01 | Binary runs and `--help` shows all subcommands | smoke | `go run ./cmd/ui-audit/ --help` | No — Wave 0 |
| CLI-01 | All 5 subcommands present in help output | unit | `go test ./... -run TestCommandTree` | No — Wave 0 |
| CLI-02 | `Save()` writes file at correct path with 0600 perms | unit | `go test ./internal/config/... -run TestSavePermissions` | No — Wave 0 |
| CLI-02 | `ResolveAPIKey()` prompts when no key exists and stdin is terminal | manual-only | interactive TTY test | — |
| CLI-03 | `ANTHROPIC_API_KEY` env var returned without reading file | unit | `go test ./internal/config/... -run TestEnvVarOverride` | No — Wave 0 |
| CLI-04 | React project detected from `package.json` | unit | `go test ./internal/detect/... -run TestDetect/react` | No — Wave 0 |
| CLI-04 | Vue project detected from `package.json` | unit | `go test ./internal/detect/... -run TestDetect/vue` | No — Wave 0 |
| CLI-04 | Electron project detected from `package.json` | unit | `go test ./internal/detect/... -run TestDetect/electron` | No — Wave 0 |
| CLI-04 | Tauri project detected from `tauri.conf.json` | unit | `go test ./internal/detect/... -run TestDetect/tauri` | No — Wave 0 |
| CLI-04 | Flutter project detected from `pubspec.yaml` | unit | `go test ./internal/detect/... -run TestDetect/flutter` | No — Wave 0 |
| CLI-04 | SwiftUI project detected from `*.xcodeproj` | unit | `go test ./internal/detect/... -run TestDetect/swiftui` | No — Wave 0 |
| CLI-04 | Plain HTML project detected from `index.html` | unit | `go test ./internal/detect/... -run TestDetect/plainhtml` | No — Wave 0 |

**Note:** CLI-02 interactive prompt path is manual-only — it requires a real TTY. All other behaviors are automatable.

### Sampling Rate

- **Per task commit:** `go test ./internal/config/... ./internal/detect/...`
- **Per wave merge:** `go test ./...`
- **Phase gate:** Full suite green before `/gsd:verify-work`

### Wave 0 Gaps

- [ ] `cmd/ui-audit/main.go` — entry point; covers CLI-01
- [ ] `internal/cmd/root.go` — Cobra root + PersistentPreRunE; covers CLI-01, CLI-02, CLI-03
- [ ] `internal/cmd/config.go` — config subcommand tree (get, set stubs); covers CLI-01, CLI-04
- [ ] `internal/cmd/run.go`, `diagnose.go`, `redesign.go`, `verify.go` — stub commands; covers CLI-01
- [ ] `internal/config/config.go` — ResolveAPIKey, Save, load; covers CLI-02, CLI-03
- [ ] `internal/config/config_test.go` — Save permissions, env override, file read; covers CLI-02, CLI-03
- [ ] `internal/detect/detect.go` — Detect(dir) function; covers CLI-04
- [ ] `internal/detect/detect_test.go` — table-driven tests for all 7+ frameworks; covers CLI-04
- [ ] `testdata/frameworks/` — synthetic project fixtures for detect tests; covers CLI-04

---

## Sources

### Primary (HIGH confidence)

- `go.mod` in this repo — confirms module path `github.com/kenstott/ui-audit-skill`, Go 1.26.1
- `proxy.golang.org/github.com/spf13/cobra/@latest` — v1.10.2 published 2025-12-03, fetched 2026-03-26
- `proxy.golang.org/golang.org/x/term/@latest` — v0.41.0 published 2026-03-10, fetched 2026-03-26
- `skills/ui-audit/SKILL.md` (this repo) — authoritative source for framework marker files (Phase 1 section, lines 129-136)
- `pkg.go.dev/github.com/spf13/cobra` — PersistentPreRunE lifecycle, AddCommand pattern
- `pkg.go.dev/golang.org/x/term` — ReadPassword(fd int) signature

### Secondary (MEDIUM confidence)

- Cobra README (raw.githubusercontent.com) — confirmed latest version v1.10.2, installation pattern
- `proxy.golang.org/github.com/spf13/viper/@latest` — v1.21.0, confirmed as not needed for single-key config

### Tertiary (LOW confidence)

- None. All critical claims verified against proxy.golang.org or official pkg.go.dev.

---

## Metadata

**Confidence breakdown:**

- Standard stack: HIGH — versions confirmed against proxy.golang.org on research date; no training-data guesses
- Architecture: HIGH — Cobra patterns verified via pkg.go.dev; config pattern is stdlib + well-established x/term
- Pitfalls: HIGH — PersistentPreRunE override is documented Cobra behavior; HOME/UserHomeDir issue is known cross-platform bug class; chmod on existing files is verified OS behavior

**Research date:** 2026-03-26
**Valid until:** 2026-05-26 (stable domain; Cobra and x/term move slowly)
