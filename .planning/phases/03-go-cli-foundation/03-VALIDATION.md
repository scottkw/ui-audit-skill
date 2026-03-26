---
phase: 3
slug: go-cli-foundation
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-03-26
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
| 3-01-01 | 01 | 1 | CLI-01 | smoke | `go run ./cmd/ui-audit/ --help` | ❌ W0 | ⬜ pending |
| 3-01-02 | 01 | 1 | CLI-01 | unit | `go test ./... -run TestCommandTree` | ❌ W0 | ⬜ pending |
| 3-02-01 | 02 | 1 | CLI-02 | unit | `go test ./internal/config/... -run TestSavePermissions` | ❌ W0 | ⬜ pending |
| 3-02-02 | 02 | 1 | CLI-02 | manual-only | interactive TTY test | — | ⬜ pending |
| 3-02-03 | 02 | 1 | CLI-03 | unit | `go test ./internal/config/... -run TestEnvVarOverride` | ❌ W0 | ⬜ pending |
| 3-03-01 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/react` | ❌ W0 | ⬜ pending |
| 3-03-02 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/vue` | ❌ W0 | ⬜ pending |
| 3-03-03 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/electron` | ❌ W0 | ⬜ pending |
| 3-03-04 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/tauri` | ❌ W0 | ⬜ pending |
| 3-03-05 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/flutter` | ❌ W0 | ⬜ pending |
| 3-03-06 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/swiftui` | ❌ W0 | ⬜ pending |
| 3-03-07 | 03 | 1 | CLI-04 | unit | `go test ./internal/detect/... -run TestDetect/plainhtml` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/config/config_test.go` — unit tests for Save, load, ResolveAPIKey, env override
- [ ] `internal/detect/detect_test.go` — table-driven tests for all 7+ frameworks
- [ ] `testdata/frameworks/` — synthetic project fixtures for detect tests

*Existing infrastructure: `go test` is available, Go 1.26.1 confirmed in go.mod.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| First-run API key prompt with no-echo input | CLI-02 | Requires real TTY for `term.ReadPassword` | 1. Remove `~/.ui-audit/config` 2. Unset `ANTHROPIC_API_KEY` 3. Run `./ui-audit config get` 4. Verify prompt appears, input not echoed, key saved to `~/.ui-audit/config` with 0600 permissions |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 5s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
