---
phase: 05-platform-rule-files
plan: 02
subsystem: platform-rule-files
tags: [windsurf, codex, agents-md, platform-rule-files, markdown]
dependency_graph:
  requires: [skills/ui-audit/SKILL.md]
  provides: [.windsurf/rules/ui-audit.md, AGENTS.md]
  affects: []
tech_stack:
  added: []
  patterns: [glob-triggered-rule, dual-context-preamble, aggressively-condensed-workflow]
key_files:
  created:
    - .windsurf/rules/ui-audit.md
    - AGENTS.md
  modified: []
decisions:
  - "Windsurf file condensed to 4,934 chars (59% reduction from SKILL.md 13,144 chars) — well within 12,000-char hard limit with ample buffer"
  - "AGENTS.md dual-context preamble explicitly addresses both frontend project users and ui-audit-skill repo contributors"
  - "AGENTS.md kept comprehensive (11,718 bytes) since 32 KiB budget allows near-full SKILL.md fidelity"
  - "Both files omit node -e dependency scripts and Graphviz diagram (Claude Code-specific content not relevant to Windsurf/Codex)"
metrics:
  duration: 147s
  completed_date: "2026-03-26T19:21:08Z"
  tasks_completed: 2
  files_created: 2
  files_modified: 0
requirements_fulfilled:
  - PLAT-02
  - PLAT-03
---

# Phase 05 Plan 02: Windsurf and Codex Rule Files Summary

Windsurf glob-triggered rule (4,934 chars) and Codex AGENTS.md (11,718 bytes) with comprehensive three-phase workflow and dual-context preamble.

## What Was Built

### Task 1: Windsurf Rule File (PLAT-02)

Created `.windsurf/rules/ui-audit.md` — a glob-triggered rule that Cascade attaches when frontend files are in context.

**Key characteristics:**
- Frontmatter: `trigger: glob` with `globs: "**/*.{tsx,jsx,vue,svelte,html,css,scss}"` (Windsurf brace-expansion format)
- Character count: 4,934 chars (hard limit: 12,000 — 59% under limit)
- Condensation strategy: No dependency check scripts, no Graphviz diagram, no dummy data in report templates — headings and column names only, inline comma lists instead of bulleted sub-lists, minimal priority descriptions

### Task 2: Codex AGENTS.md (PLAT-03)

Created `AGENTS.md` at project root — Codex reads this on every session.

**Key characteristics:**
- No frontmatter (file starts with `# UI Audit` — Codex would display YAML as raw text)
- Byte count: 11,718 bytes (hard limit: 32,768 — 64% under limit)
- Dual-context preamble addresses both frontend project users and ui-audit-skill repo contributors
- Comprehensive content: full priority table with detailed "What to Check" column, complete report templates with example data rows, detection priority order, Invocation section

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None. Both files contain complete workflow instructions. No placeholder content or hardcoded empty values.

## Verification Results

```
Windsurf file: EXISTS
.windsurf/rules/ui-audit.md character count: 4934 (limit: 12000) — PASS
AGENTS.md byte count: 11718 (limit: 32768) — PASS
No node -e scripts in either file — PASS
trigger: glob present in Windsurf frontmatter — PASS
globs: brace-expansion string present in Windsurf frontmatter — PASS
# UI Audit as first line of AGENTS.md (no frontmatter) — PASS
Dual-context preamble in AGENTS.md — PASS
All three phases present in both files — PASS
All four report filenames referenced in both files — PASS
```

## Commits

| Task | Commit | Files |
|------|--------|-------|
| 1: Windsurf rule file | 8188be7 | `.windsurf/rules/ui-audit.md` |
| 2: Codex AGENTS.md | 87bea98 | `AGENTS.md` |

## Self-Check: PASSED

Files verified:
- `.windsurf/rules/ui-audit.md` — EXISTS, 4934 chars, valid frontmatter
- `AGENTS.md` — EXISTS, 11718 bytes, no frontmatter, dual-context preamble
