---
phase: 5
slug: platform-rule-files
status: complete
nyquist_compliant: true
wave_0_complete: true
created: 2026-03-26
---

# Phase 5 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | None (no test runner for markdown files) |
| **Config file** | none |
| **Quick run command** | `wc -m .windsurf/rules/ui-audit.md && wc -c AGENTS.md` |
| **Full suite command** | `test -f .cursor/rules/ui-audit.mdc && test -f .windsurf/rules/ui-audit.md && test -f AGENTS.md && test -f .continue/rules/ui-audit.md && wc -m .windsurf/rules/ui-audit.md && wc -c AGENTS.md` |
| **Estimated runtime** | ~1 second |

---

## Sampling Rate

- **After every task commit:** Run smoke test for the file just created
- **After every plan wave:** Run full suite command
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 1 second

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 05-01-01 | 01 | 1 | PLAT-01 | smoke | `test -f .cursor/rules/ui-audit.mdc && head -6 .cursor/rules/ui-audit.mdc` | ✅ | ✅ green |
| 05-01-02 | 01 | 1 | PLAT-02 | smoke | `test -f .windsurf/rules/ui-audit.md && wc -m .windsurf/rules/ui-audit.md` | ✅ | ✅ green |
| 05-01-03 | 01 | 1 | PLAT-03 | smoke | `test -f AGENTS.md && wc -c AGENTS.md` | ✅ | ✅ green |
| 05-01-04 | 01 | 1 | PLAT-04 | smoke | `test -f .continue/rules/ui-audit.md && grep -q "^name:" .continue/rules/ui-audit.md` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `.cursor/rules/ui-audit.mdc` — covers PLAT-01
- [x] `.windsurf/rules/ui-audit.md` — covers PLAT-02
- [x] `AGENTS.md` — covers PLAT-03
- [x] `.continue/rules/ui-audit.md` — covers PLAT-04

*(All four files are the deliverables themselves — no pre-existing test infrastructure exists for them)*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Cursor auto-attaches rule when editing frontend files | PLAT-01 | Requires running Cursor IDE with rule installed | Open a `.tsx` file in Cursor, verify rule activates in AI panel |
| Windsurf presents three-phase workflow to Cascade | PLAT-02 | Requires running Windsurf IDE | Open a frontend file, verify Cascade picks up the workflow |
| Codex triggers audit workflow from AGENTS.md | PLAT-03 | Requires running Codex CLI | Run Codex in repo with AGENTS.md, verify audit instructions appear |
| Continue.dev activates for frontend file globs | PLAT-04 | Requires running Continue.dev extension | Open a frontend file with Continue.dev, verify rule loads |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 1s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** ✅ approved

## Validation Audit 2026-03-26

| Metric | Count |
|--------|-------|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |

All 4 requirements (PLAT-01 through PLAT-04) have automated smoke tests that pass green. No gaps to fill.
