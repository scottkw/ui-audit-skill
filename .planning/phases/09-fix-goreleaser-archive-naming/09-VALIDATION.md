---
phase: 9
slug: fix-goreleaser-archive-naming
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-03-27
---

# Phase 9 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go `testing` standard library |
| **Config file** | none — standard `go test` |
| **Quick run command** | `go test ./internal/distribution/... -run TestGoReleaserProjectName -v` |
| **Full suite command** | `go test ./internal/distribution/... -v` |
| **Estimated runtime** | ~2 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/distribution/... -run TestGoReleaserProjectName -v`
- **After every plan wave:** Run `go test ./internal/distribution/... -v`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 5 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 09-01-01 | 01 | 0 | NPM-04 | unit | `go test ./internal/distribution/... -run TestGoReleaserProjectName -v` | ❌ W0 | ⬜ pending |
| 09-01-02 | 01 | 1 | NPM-04 | config | `grep 'project_name: ui-audit' .goreleaser.yaml` | ✅ | ⬜ pending |
| 09-01-03 | 01 | 2 | NPM-04 | smoke | `goreleaser release --snapshot --clean && ls dist/ui-audit_*.tar.gz` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `TestGoReleaserProjectName` in `internal/distribution/goreleaser_test.go` — asserts `project_name: ui-audit` present in `.goreleaser.yaml`
- [ ] Smoke test verification via `goreleaser release --snapshot --clean`

*Existing test infrastructure (`assertContains`, `repoRoot`, `readFile` helpers) covers all needs.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| — | — | — | — |

*All phase behaviors have automated verification.*

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 5s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
