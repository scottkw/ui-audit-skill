---
trigger: glob
globs: "**/*.{tsx,jsx,vue,svelte,html,css,scss}"
---

# UI Audit — Diagnose, Redesign, Verify

A three-phase UI/UX improvement cycle. Each phase writes a persistent report to `.ui-audit/` so context survives across sessions.

## Reports

Create the output directory before starting:

```bash
mkdir -p .ui-audit
```

| Phase | File | Purpose |
|-------|------|---------|
| 1 | `.ui-audit/ui-audit-diagnosis.md` | Full audit findings — source of truth for Phases 2 and 3 |
| 2 | `.ui-audit/ui-audit-redesign.md` | Changes made, aesthetic direction, files modified |
| 3 | `.ui-audit/ui-audit-verification.md` | Before/after comparison and regression check |
| — | `.ui-audit/ui-audit-summary.md` | Final roll-up after Phase 3 passes |

## Phase 1: DIAGNOSE

1. **Detect stack.** Scan for: `package.json` (React, Vue, Svelte, Next.js), `wails.json`/`go.mod` (Wails), `tauri.conf.json` (Tauri), `electron-builder.yml` (Electron), `pubspec.yaml` (Flutter), `*.xcodeproj` (SwiftUI), plain HTML/CSS/JS.

2. **Locate UI source files.** Look in `src/`, `frontend/src/`, `app/`, `pages/`, `components/`, and any CSS/SCSS/Tailwind config files.

3. **Audit against all priority categories:**

   | Priority | Category | What to Check |
   |----------|----------|---------------|
   | 1 | Accessibility | Contrast, focus, keyboard nav, aria-labels, alt text |
   | 2 | Touch & Interaction | Target sizes, spacing, loading feedback |
   | 3 | Performance | Image formats, lazy loading, CLS, bundle splitting |
   | 4 | Style Selection | Consistency, emoji-as-icons, mixed styles |
   | 5 | Layout & Responsive | Mobile-first, viewport meta, horizontal scroll |
   | 6 | Typography & Color | Font scale, line height, semantic color tokens |
   | 7 | Animation | Duration, transform-only, reduced-motion support |
   | 8 | Forms & Feedback | Labels, error placement, empty states, validation |
   | 9 | Navigation | Back behavior, deep linking, nav limits |
   | 10 | Charts & Data | Legends, tooltips, accessible colors |

4. **Write `.ui-audit/ui-audit-diagnosis.md`:**
   - Heading: `# UI Audit — Diagnosis Report`
   - Sections: `## Summary`, `## Design System Recommendation`, `## Findings by Priority`
   - Per-priority subsection heading: `### P1: Accessibility (CRITICAL)`
   - Findings table columns: `# | Rule | File | Line | Current | Required | Severity`
   - Final section: `## Files Scanned`

5. Present a summary to the user (not the full report). Ask which areas to address in Phase 2.

## Phase 2: REDESIGN

Read `.ui-audit/ui-audit-diagnosis.md` from disk before starting — do not rely on conversation context alone.

1. **Scope the work.** Based on user selection, identify which components and pages to redesign. Focus on the highest-impact areas.

2. **Establish aesthetic direction.** Define: purpose and audience of the app, bold aesthetic tone (not generic), constraints (existing framework, brand), what makes the design memorable.

3. **Implement changes.** Write production-grade code that fixes diagnosed issues, elevates visual quality, and maintains existing functionality. Use the project's existing framework.

4. **Preserve non-UI code.** Do not refactor business logic, change routing, restructure directories, or alter anything outside UI scope.

5. **Write `.ui-audit/ui-audit-redesign.md`:**
   - Heading: `# UI Audit — Redesign Report`
   - Sections: `## Aesthetic Direction`, `## Issues Addressed`, `## Files Changed`, `## Design Decisions`
   - Issues table columns: `Diagnosis # | Rule | Action Taken`
   - Files table columns: `File | Change Summary`

## Phase 3: VERIFY

Read both `.ui-audit/ui-audit-diagnosis.md` and `.ui-audit/ui-audit-redesign.md` from disk before starting.

1. **Re-audit changed components** against the same P1–P10 checklist from Phase 1.

2. **Check for regressions:** accessibility (contrast, focus, keyboard), touch targets, performance (images, layout shift), reduced-motion animation, forms (labels, error handling).

3. **Write `.ui-audit/ui-audit-verification.md`:**
   - Heading: `# UI Audit — Verification Report`
   - Sections: `## Before / After Comparison`, `## Score`, `## Regressions`, `## New Issues Introduced`, `## Verdict`
   - Comparison table columns: `Diagnosis # | Rule | Severity | Status | Notes`
   - Status values: `FIXED`, `IMPROVED`, `UNCHANGED`, `REGRESSED`
   - Score fields: Issues in scope, Fixed, Improved, Unchanged, Regressed

4. **Verdict: FAIL** — fix regressions by looping back to Phase 2, then re-verify. Append a `## Re-verification <N>` section rather than overwriting.

5. **Verdict: PASS** — write `.ui-audit/ui-audit-summary.md`:
   - Heading: `# UI Audit — Summary`
   - Sections: `## Overview`, `## Aesthetic Direction`, `## Key Changes`, `## Files Changed`, `## Remaining Work`, `## Reports`
   - Overview fields: Issues diagnosed, Fixed, Improved, Remaining, Regressions introduced and resolved, Verification loops
