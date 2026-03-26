---
phase: 03-go-cli-foundation
plan: "01"
subsystem: go-cli
tags: [go, config, detect, tdd, internal-packages]
dependency_graph:
  requires: [02-report-schema-02-01]
  provides: [config-package, detect-package]
  affects: [03-02-cobra-command-tree]
tech_stack:
  added: [golang.org/x/term@v0.41.0, golang.org/x/sys@v0.42.0]
  patterns: [tdd-red-green, table-driven-tests, testdata-fixtures]
key_files:
  created:
    - internal/config/config.go
    - internal/config/config_test.go
    - internal/detect/detect.go
    - internal/detect/detect_test.go
    - testdata/frameworks/react/package.json
    - testdata/frameworks/vue/package.json
    - testdata/frameworks/electron/package.json
    - testdata/frameworks/tauri/tauri.conf.json
    - testdata/frameworks/wails/wails.json
    - testdata/frameworks/flutter/pubspec.yaml
    - testdata/frameworks/swiftui/App.xcodeproj/.gitkeep
    - testdata/frameworks/plain-html/index.html
    - go.sum
  modified:
    - go.mod
decisions:
  - "config.Save uses os.UserHomeDir() (not os.Getenv(HOME)) for cross-platform path resolution"
  - "Explicit os.Chmod(path, 0600) after WriteFile enforces perms on existing config files"
  - "Detect detection order: Tauri > Wails > Flutter > SwiftUI > package.json inspection > PlainHTML > Unknown"
  - "Electron wins over React in package.json inspection — more specific framework takes precedence"
  - "PlainHTML only detected when index.html exists AND package.json is absent"
metrics:
  duration: 146s
  completed_date: "2026-03-26"
  tasks_completed: 2
  tasks_total: 2
  files_created: 13
  files_modified: 1
---

# Phase 03 Plan 01: Config and Detect Packages Summary

Config package with JWT-safe API key persistence (0600 permissions, env var override, no-echo prompt) and framework detection identifying 8 frontend frameworks via filesystem markers using table-driven TDD.

## What Was Built

### Task 1: Config Package

`internal/config/config.go` exports three functions:

- `ResolveAPIKey() (string, error)` — checks `ANTHROPIC_API_KEY` env var first, then reads `~/.ui-audit/config`, then prompts interactively if stdin is a TTY, otherwise returns a descriptive error
- `Save(apiKey string) error` — writes JSON to `~/.ui-audit/config` using `os.UserHomeDir()` (cross-platform), `os.MkdirAll` for the directory, `os.WriteFile` with 0600 perms, and an explicit `os.Chmod` call to enforce permissions even on existing files
- `MaskKey(key string) string` — formats keys for display: `(not set)` / `****` / `****...XXXX`

10 unit tests cover all behaviors including the permission enforcement and env var override scenarios.

### Task 2: Detect Package

`internal/detect/detect.go` exports:

- `type Framework string` with 9 constants: React, Vue, Electron, Tauri, Wails, Flutter, SwiftUI, PlainHTML, Unknown
- `type DetectionResult struct { Framework Framework; Markers []string }`
- `func Detect(dir string) DetectionResult` — stat-based detection, most-specific-first order, checks only project root and `src-tauri/` (no full tree walk)

Detection order encodes specificity: Tauri config files win over package.json frameworks, and within package.json inspection, Electron wins over React (Electron apps often include React as a dependency).

11 unit tests using table-driven pattern with `testdata/frameworks/` fixtures, including the `ElectronOverReact` edge case.

## Verification

```
go test ./internal/config/... -v -count=1  -> 10/10 PASS
go test ./internal/detect/... -v -count=1  -> 11/11 PASS
go test ./... -count=1                     -> all 3 packages PASS (no regressions)
go vet ./...                               -> clean
```

## Deviations from Plan

None — plan executed exactly as written. The research-provided patterns (os.UserHomeDir, explicit Chmod, detection order) were followed verbatim.

## Commits

- `fbbb9f1`: feat(03-01): config package — ResolveAPIKey, Save, MaskKey
- `ff75710`: feat(03-01): detect package — framework detection with test fixtures

## Known Stubs

None. Both packages are fully implemented with real logic, no placeholder returns.

## Self-Check: PASSED
