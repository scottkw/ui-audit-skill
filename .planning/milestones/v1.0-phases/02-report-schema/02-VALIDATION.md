---
phase: 2
slug: report-schema
status: approved
nyquist_compliant: true
wave_0_complete: true
created: 2026-03-26
---

# Phase 2 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (stdlib) |
| **Config file** | none (go.mod provides module context) |
| **Quick run command** | `go test ./internal/report/...` |
| **Full suite command** | `go test ./...` |
| **Estimated runtime** | ~0.4 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/report/...`
- **After every plan wave:** Run `go test ./...`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 1 second

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 02-01-01 | 01 | 1 | RPT-01 | unit | `go test ./internal/report/... -run TestDiagnosisFixture` | ✅ | ✅ green |
| 02-01-02 | 01 | 1 | RPT-01 | unit | `go test ./internal/report/... -run TestFixtureCount` | ✅ | ✅ green |
| 02-01-03 | 01 | 1 | RPT-01 | integration | `go test ./internal/report/... -run TestSectionOrder` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `go.mod` — initialize Go module (`go mod init`)
- [x] `internal/report/schema_test.go` — parity tests for schema constants
- [x] `testdata/` — directory with 4 golden fixture files

*All Wave 0 requirements completed during phase execution.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Skill output headings match fixtures | RPT-01 | Requires running Claude Code skill | Run `/ui-audit` on a test project, diff `.ui-audit/` headings against `testdata/` |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 2s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** approved 2026-03-26

---

## Validation Audit 2026-03-26

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |

**Test Results:** 10/10 tests pass (`go test ./internal/report/... -v`):
- TestDiagnosisFixtureContainsAllHeadings
- TestDiagnosisFixtureContainsAllPriorities
- TestDiagnosisColumnHeaders
- TestRedesignFixtureContainsAllHeadings
- TestRedesignColumnHeaders
- TestVerificationFixtureContainsAllHeadings
- TestVerificationColumnHeaders
- TestSummaryFixtureContainsAllHeadings
- TestSectionOrder (4 subtests)
- TestFixtureCount
