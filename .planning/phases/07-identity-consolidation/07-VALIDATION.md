---
phase: 7
slug: identity-consolidation
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-03-26
---

# Phase 7 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go `testing` (stdlib) |
| **Config file** | none — uses `go test` directly |
| **Quick run command** | `go test ./internal/distribution/... -run TestPlugin -v` |
| **Full suite command** | `go test ./... -v` |
| **Estimated runtime** | ~5 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/distribution/... -run TestPlugin -v`
- **After every plan wave:** Run `go test ./... -v`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 5 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 07-01-01 | 01 | 1 | PLUG-02 | unit | `go test ./internal/distribution/... -run TestPluginIdentityConsistency -v` | No — Wave 0 | ⬜ pending |
| 07-01-02 | 01 | 1 | PLUG-04 | unit | `go test ./internal/distribution/... -run TestPluginIdentityConsistency -v` | No — Wave 0 | ⬜ pending |
| 07-01-03 | 01 | 1 | PLUG-04 | smoke | `claude plugin validate .` | ✅ exists | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/distribution/plugin_test.go` — stubs for PLUG-02, PLUG-04 identity assertions (TestPluginIdentityConsistency)

*Existing test infrastructure (go test, goreleaser_test.go, npm_test.go) covers the framework. Only the new test file is needed.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| marketplace SHA resolves on GitHub | PLUG-04 | Requires network access to GitHub API | After push: `gh api repos/scottkw/ui-audit-skill/commits/{sha} --jq .sha` returns the pinned SHA |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 5s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
