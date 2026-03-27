---
phase: 9
slug: fix-goreleaser-archive-naming
status: complete
nyquist_compliant: true
wave_0_complete: true
created: 2026-03-27
audited: 2026-03-27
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
| 09-01-01 | 01 | 0 | NPM-04 | unit | `go test ./internal/distribution/... -run TestGoReleaserProjectName -v` | ✅ `goreleaser_test.go:122` | ✅ green |
| 09-01-02 | 01 | 1 | NPM-04 | config | `grep 'project_name: ui-audit' .goreleaser.yaml` | ✅ | ✅ green |
| 09-01-03 | 01 | 2 | NPM-04 | smoke | `goreleaser release --snapshot --clean && ls dist/ui-audit_*.tar.gz` | N/A | ⚠️ manual-only |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `TestGoReleaserProjectName` in `internal/distribution/goreleaser_test.go` — asserts `project_name: ui-audit` present in `.goreleaser.yaml`
- [x] Smoke test verification — moved to Manual-Only (requires `goreleaser` binary, release-time only)

*Existing test infrastructure (`assertContains`, `repoRoot`, `readFile` helpers) covers all needs.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Snapshot build produces `ui-audit_*.tar.gz` | NPM-04 | Requires `goreleaser` binary installed locally | `goreleaser release --snapshot --clean && ls dist/ui-audit_*.tar.gz` |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 5s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** ✅ approved (2026-03-27)

---

## Validation Audit 2026-03-27

| Metric | Count |
|--------|-------|
| Gaps found | 1 |
| Resolved | 0 |
| Escalated | 1 (smoke test → manual-only) |

**Summary:** `TestGoReleaserProjectName` exists and passes GREEN. Config check (`grep`) confirms `project_name: ui-audit` present. Smoke test appropriately moved to manual-only — requires `goreleaser` binary which is a release-time dependency, not a dev-time requirement. All 11 distribution tests pass.
