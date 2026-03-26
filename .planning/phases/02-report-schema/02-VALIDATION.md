---
phase: 2
slug: report-schema
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-03-26
---

# Phase 2 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (stdlib) |
| **Config file** | none — Wave 0 installs (go mod init) |
| **Quick run command** | `go test ./internal/report/...` |
| **Full suite command** | `go test ./...` |
| **Estimated runtime** | ~2 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/report/...`
- **After every plan wave:** Run `go test ./...`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 2 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 02-01-01 | 01 | 1 | RPT-01 | unit | `go test ./internal/report/... -run TestSchemaConstants` | ❌ W0 | ⬜ pending |
| 02-01-02 | 01 | 1 | RPT-01 | fixture | `go test ./internal/report/... -run TestFixtures` | ❌ W0 | ⬜ pending |
| 02-01-03 | 01 | 1 | RPT-01 | integration | `diff <(skill output headings) <(fixture headings)` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `go.mod` — initialize Go module (`go mod init`)
- [ ] `internal/report/schema_test.go` — test stubs for schema constants
- [ ] `testdata/` — directory for golden fixture files

*If none: "Existing infrastructure covers all phase requirements."*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Skill output headings match fixtures | RPT-01 | Requires running Claude Code skill | Run `/ui-audit` on a test project, diff `.ui-audit/` headings against `testdata/` |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 2s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
