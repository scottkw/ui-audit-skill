---
phase: 4
slug: go-cli-api-integration
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-03-26
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go `testing` package (stdlib) |
| **Config file** | none — standard `go test ./...` |
| **Quick run command** | `go test ./internal/...` |
| **Full suite command** | `go test ./...` |
| **Estimated runtime** | ~5 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/...`
- **After every plan wave:** Run `go test ./...`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 5 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 04-01-01 | 01 | 1 | CLI-05 | integration | `go test ./internal/claude/... -run TestStream` | ❌ W0 | ⬜ pending |
| 04-01-02 | 01 | 1 | CLI-05 | integration | `go test ./internal/claude/... -run TestStreamMidStreamError` | ❌ W0 | ⬜ pending |
| 04-01-03 | 01 | 1 | CLI-05 | integration | `go test ./internal/claude/... -run TestStreamBadAPIKey` | ❌ W0 | ⬜ pending |
| 04-02-01 | 02 | 2 | RPT-02 | integration | `go test ./internal/cmd/... -run TestDiagnoseWritesReport` | ❌ W0 | ⬜ pending |
| 04-02-02 | 02 | 2 | RPT-02 | integration | `go test ./internal/cmd/... -run TestRedesignWritesReport` | ❌ W0 | ⬜ pending |
| 04-02-03 | 02 | 2 | RPT-02 | integration | `go test ./internal/cmd/... -run TestVerifyWritesReport` | ❌ W0 | ⬜ pending |
| 04-02-04 | 02 | 2 | RPT-03 | integration | `go test ./internal/cmd/... -run TestReportSchemaParity` | ❌ W0 | ⬜ pending |
| 04-02-05 | 02 | 2 | CLI-05 | integration | `go test ./internal/cmd/... -run TestRunChaining` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/claude/stream_test.go` — uses `httptest.Server` to serve canned SSE; covers happy path + mid-stream error + bad API key
- [ ] `internal/cmd/diagnose_test.go` — integration test with fake HTTP server; asserts report file headings
- [ ] `internal/cmd/redesign_test.go` — same pattern for redesign
- [ ] `internal/cmd/verify_test.go` — same pattern for verify
- [ ] `internal/cmd/run_test.go` — tests sequential chaining

*(Existing `internal/report/schema_test.go` and `internal/detect/detect_test.go` pass and do not need changes.)*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Terminal streaming output renders progressively | CLI-05 | Requires visual inspection of real-time output | Run `ui-audit diagnose` against a real project, observe text streaming to terminal |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 5s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
