---
phase: 3
slug: go-cli-foundation
status: complete
nyquist_compliant: true
wave_0_complete: true
created: 2026-03-26
updated: 2026-03-26
---

# Phase 3 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go stdlib `testing` package |
| **Config file** | none — standard `go test` invocation |
| **Quick run command** | `go test ./internal/config/... ./internal/detect/...` |
| **Full suite command** | `go test ./...` |
| **Estimated runtime** | ~5 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/config/... ./internal/detect/...`
- **After every plan wave:** Run `go test ./...`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 5 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 3-01-01 | 01 | 1 | CLI-01 | smoke | `go test ./internal/cmd/... -run TestHelpOutputListsAllSubcommands` | ✅ | ✅ green |
| 3-01-02 | 01 | 1 | CLI-01 | unit | `go test ./internal/cmd/... -run TestCommandTree` | ✅ | ✅ green |
| 3-02-01 | 02 | 1 | CLI-02 | unit | `go test ./internal/config/... -run TestSavePermissions` | ✅ | ✅ green |
| 3-02-02 | 02 | 1 | CLI-02 | manual-only | interactive TTY test | — | ⬜ pending |
| 3-02-03 | 02 | 1 | CLI-03 | unit | `go test ./internal/config/... -run TestEnvVarOverride` | ✅ | ✅ green |
| 3-03-01 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/react` | ✅ | ✅ green |
| 3-03-02 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/vue` | ✅ | ✅ green |
| 3-03-03 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/electron` | ✅ | ✅ green |
| 3-03-04 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/tauri` | ✅ | ✅ green |
| 3-03-05 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/flutter` | ✅ | ✅ green |
| 3-03-06 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/swiftui` | ✅ | ✅ green |
| 3-03-07 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/plainhtml` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `internal/config/config_test.go` — unit tests for Save, load, ResolveAPIKey, env override
- [x] `internal/detect/detect_test.go` — table-driven tests for all 7+ frameworks
- [x] `testdata/frameworks/` — synthetic project fixtures for detect tests
- [x] `internal/cmd/command_tree_test.go` — TestCommandTree and TestHelpOutputListsAllSubcommands

*Existing infrastructure: `go test` is available, Go 1.26.1 confirmed in go.mod.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| First-run API key prompt with no-echo input | CLI-02 | Requires real TTY for `term.ReadPassword` | 1. Remove `~/.ui-audit/config` 2. Unset `ANTHROPIC_API_KEY` 3. Run `./ui-audit config get` 4. Verify prompt appears, input not echoed, key saved to `~/.ui-audit/config` with 0600 permissions |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 5s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** 2026-03-26 — all gaps resolved, full suite green
