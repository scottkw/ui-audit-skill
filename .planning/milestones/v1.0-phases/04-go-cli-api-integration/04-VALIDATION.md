---
phase: 4
slug: go-cli-api-integration
status: complete
nyquist_compliant: true
wave_0_complete: true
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
| 04-01-01 | 01 | 1 | CLI-05 | integration | `go test ./internal/claude/... -run TestStream` | ✅ | ✅ green |
| 04-01-02 | 01 | 1 | CLI-05 | integration | `go test ./internal/claude/... -run TestStreamMidStreamError` | ✅ | ✅ green |
| 04-01-03 | 01 | 1 | CLI-05 | integration | `go test ./internal/claude/... -run TestStreamBadAPIKey` | ✅ | ✅ green |
| 04-02-01 | 02 | 2 | RPT-02 | integration | `go test ./internal/cmd/... -run TestDiagnoseWritesReport` | ✅ | ✅ green |
| 04-02-02 | 02 | 2 | RPT-02 | integration | `go test ./internal/cmd/... -run TestRedesignWritesReport` | ✅ | ✅ green |
| 04-02-03 | 02 | 2 | RPT-02 | integration | `go test ./internal/cmd/... -run TestVerifyWritesReport` | ✅ | ✅ green |
| 04-02-04 | 02 | 2 | RPT-03 | integration | `go test ./internal/cmd/... -run TestReportSchemaParity` | ✅ | ✅ green |
| 04-02-05 | 02 | 2 | CLI-05 | integration | `go test ./internal/cmd/... -run TestRunChaining` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `internal/claude/stream_test.go` — uses `httptest.Server` to serve canned SSE; covers happy path + mid-stream error + bad API key
- [x] `internal/cmd/audit_test.go` — integration tests with fake HTTP server; asserts report file headings for diagnose, redesign, verify, schema parity, run chaining, and stream error

*(Existing `internal/report/schema_test.go` and `internal/detect/detect_test.go` pass and do not need changes.)*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Terminal streaming output renders progressively | CLI-05 | Requires visual inspection of real-time output | Run `ui-audit diagnose` against a real project, observe text streaming to terminal |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 5s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** approved 2026-03-26

## Validation Audit 2026-03-26

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |

All 8 tasks have existing passing integration tests. No gaps detected — all requirements (CLI-05, RPT-02, RPT-03) have automated verification coverage.
