---
phase: 8
slug: npm-platform-binary-publishing
status: complete
nyquist_compliant: true
wave_0_complete: true
created: 2026-03-27
---

# Phase 8 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | None (CI-only workflow change; no unit tests for YAML) |
| **Config file** | N/A |
| **Quick run command** | `yamllint .github/workflows/release.yml` |
| **Full suite command** | Push a `v*-test` tag and inspect CI logs |
| **Estimated runtime** | ~2 seconds (yamllint) / ~5 minutes (full CI) |

---

## Sampling Rate

- **After every task commit:** Run `yamllint .github/workflows/release.yml` (structural validation)
- **After every plan wave:** Visual review of release.yml diff for correct step ordering
- **Before `/gsd:verify-work`:** Full CI run on a test tag must complete successfully
- **Max feedback latency:** 2 seconds (yamllint)

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 08-01-01 | 01 | 1 | NPM-04 | structural | `yamllint .github/workflows/release.yml` | ✅ | ✅ green |
| 08-01-02 | 01 | 1 | NPM-04 | structural | `grep -c 'gh release download' .github/workflows/release.yml` | ✅ | ✅ green |
| 08-01-03 | 01 | 1 | NPM-04 | structural | `grep -c 'npm publish --access public' .github/workflows/release.yml` returns 5+ | ✅ | ✅ green |
| 08-01-04 | 01 | 1 | NPM-04 | smoke (CI) | Push test tag and verify CI passes | N/A (CI) | ⬜ manual-only |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

*Existing infrastructure covers all phase requirements. No test files need to be created.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Platform sub-packages published before main | NPM-04 | Publish ordering only observable in CI logs | Push tag, check CI log for 4 platform publish steps before main publish step |
| `npx @scottkw/ui-audit run --help` works | NPM-04 | Requires published packages on npm registry | After successful CI publish, run `npx @scottkw/ui-audit run --help` on macOS |

---

## Validation Audit 2026-03-27

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |

All 3 automatable tasks pass green. 1 task (CI smoke test) is manual-only by nature.

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 2s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** approved
