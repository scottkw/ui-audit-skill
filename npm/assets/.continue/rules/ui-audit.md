---
name: UI Audit
globs: ["**/*.tsx", "**/*.jsx", "**/*.vue", "**/*.svelte", "**/*.html", "**/*.css", "src/**/*.ts", "src/**/*.js"]
alwaysApply: false
description: "Three-phase UI/UX audit: diagnose issues against 99 UX rules, redesign with intentional aesthetics, verify no regressions"
---

# UI Audit — Diagnose, Redesign, Verify

Orchestrates a full UI/UX improvement cycle through three phases: **DIAGNOSE** (audit against 99 UX rules), **REDESIGN** (implement improvements with intentional aesthetics), and **VERIFY** (confirm fixes and check for regressions). All findings are persisted to disk in `.ui-audit/` so the workflow survives context window resets and long sessions.

Invoke with: "audit my UI", "diagnose and fix my UI issues", "run a UI/UX review", or request individual phases by name.

## Report Directory

Create the report directory at the start of every workflow:

```bash
mkdir -p .ui-audit
```

| Phase | File | Purpose |
|-------|------|---------|
| 1 | `.ui-audit/ui-audit-diagnosis.md` | Full audit findings — source of truth for Phases 2 and 3 |
| 2 | `.ui-audit/ui-audit-redesign.md` | What was changed, why, and the aesthetic direction taken |
| 3 | `.ui-audit/ui-audit-verification.md` | Before/after comparison and regression check |
| — | `.ui-audit/ui-audit-summary.md` | Final roll-up written after Phase 3 completes cleanly |

If context is lost mid-workflow, re-read the reports from disk to restore state.

Suggest the user add `.ui-audit/` to `.gitignore` unless they want to track reports in version control.

## Phase 1: DIAGNOSE

1. **Detect the stack.** Scan the project for framework markers:
   - `package.json` — React, Vue, Svelte, Next.js, or other JS framework
   - `wails.json` or `go.mod` with Wails imports — Go + web frontend
   - `tauri.conf.json` — Tauri
   - `electron-builder.yml` or `main.js` with electron imports — Electron
   - `pubspec.yaml` — Flutter
   - `*.xcodeproj` or SwiftUI files — SwiftUI/UIKit
   - Plain HTML/CSS/JS — no framework

2. **Locate UI source files.** Find components, pages, stylesheets, and assets. Typical locations:
   - `src/`, `frontend/src/`, `app/`, `pages/`, `components/`
   - CSS/SCSS/Tailwind config files
   - Theme or design token files

3. **Run the audit.** Evaluate the codebase against all ten priority categories:

   | Priority | Category | What to Check |
   |----------|----------|---------------|
   | 1 | Accessibility | Contrast ratios (4.5:1 min), focus states, keyboard nav, aria-labels, alt text |
   | 2 | Touch & Interaction | Touch target sizes (44px min), tap spacing, loading feedback, hover-only reliance |
   | 3 | Performance | Image formats (WebP/AVIF), lazy loading, CLS, bundle splitting |
   | 4 | Style Selection | Visual consistency, emoji-as-icons anti-pattern, mixed style systems |
   | 5 | Layout & Responsive | Mobile-first breakpoints, viewport meta tag, horizontal scroll prevention |
   | 6 | Typography & Color | Modular font scale, line height, semantic color tokens, contrast |
   | 7 | Animation | Duration (≤400ms), transform-only props, prefers-reduced-motion support |
   | 8 | Forms & Feedback | Field labels, error placement, empty states, validation feedback |
   | 9 | Navigation | Back behavior, deep linking, breadcrumbs, nav item limits |
   | 10 | Charts & Data | Legends, tooltips, colorblind-safe palettes |

4. **Write `.ui-audit/ui-audit-diagnosis.md`** using this structure:

```markdown
# UI Audit — Diagnosis Report
Generated: <timestamp>
Project: <project-name>
Stack: <detected framework(s)>

## Summary
- **Total issues found:** <count>
- **Critical:** <count> | **High:** <count> | **Medium:** <count> | **Low:** <count>

## Design System Recommendation
<recommended design system based on stack and purpose>

## Findings by Priority

### P1: Accessibility (CRITICAL)
| # | Rule | File | Line | Current | Required | Severity |
|---|------|------|------|---------|----------|----------|

### P2: Touch & Interaction
| # | Rule | File | Line | Current | Required | Severity |
|---|------|------|------|---------|----------|----------|

<repeat for each category with findings>

## Files Scanned
<list of files reviewed>
```

5. **Present the summary** (not the full report — it's on disk). Ask which areas to address in the redesign phase.

## Phase 2: REDESIGN

**Before starting:** Read `.ui-audit/ui-audit-diagnosis.md` to load the full findings. Do not rely on conversation context alone.

1. **Scope the work.** Based on user selection from Phase 1, identify which components/pages to redesign. Focus on highest-impact areas — don't boil the ocean.

2. **Establish aesthetic direction.** Define:
   - Purpose and target audience of the app
   - Bold aesthetic tone (not generic — pick a clear design point-of-view)
   - Constraints: existing framework, design system, brand guidelines
   - What makes this UI memorable and distinctive

3. **Implement changes.** Write production-grade code that:
   - Fixes every diagnosed issue in scope
   - Elevates visual quality with a clear aesthetic direction
   - Maintains existing functionality — this is UI improvement, not a rewrite
   - Uses the project's existing framework and tooling

4. **Preserve what works.** Do NOT refactor business logic, change routing, restructure directories, or alter non-UI code. Touch only what must change for the UI improvement.

5. **Write `.ui-audit/ui-audit-redesign.md`** using this structure:

```markdown
# UI Audit — Redesign Report
Generated: <timestamp>

## Aesthetic Direction
- **Tone:** <chosen direction, e.g., "refined minimalist with warm accents">
- **Rationale:** <why this fits the app's purpose and audience>

## Issues Addressed
| Diagnosis # | Rule | Action Taken |
|-------------|------|-------------|

## Files Changed
| File | Change Summary |
|------|---------------|

## Design Decisions
<brief notes on non-obvious choices — font pairings, dark vs. light, spacing rationale>
```

## Phase 3: VERIFY

**Before starting:** Read both `.ui-audit/ui-audit-diagnosis.md` and `.ui-audit/ui-audit-redesign.md` to load full context.

1. **Re-audit changed components** against the same priority checklist from Phase 1.

2. **Check for regressions.** Specifically verify:
   - Accessibility not degraded (contrast ratios, focus indicators, keyboard flow)
   - Touch targets still meet minimums (44px)
   - No new performance issues (image sizes, layout shift, render blocking)
   - Animation still respects `prefers-reduced-motion`
   - Forms still have proper labels and error handling

3. **Write `.ui-audit/ui-audit-verification.md`** using this structure:

```markdown
# UI Audit — Verification Report
Generated: <timestamp>

## Before / After Comparison
| Diagnosis # | Rule | Severity | Status | Notes |
|-------------|------|----------|--------|-------|

Status values: FIXED | IMPROVED | UNCHANGED | REGRESSED

## Score
- **Issues in scope:** <count>
- **Fixed:** <count> | **Improved:** <count> | **Unchanged:** <count> | **Regressed:** <count>

## Regressions (if any)
<detail each regression: file, line, what went wrong, how to fix>

## New Issues Introduced
<any issues not in the original diagnosis that the redesign created>

## Verdict
**PASS** — no regressions, safe to finalize.
**FAIL** — regressions found, loop back to Phase 2.
```

4. **If verdict is FAIL:** Fix the regressions (loop back to Phase 2), then re-verify. Append a `## Re-verification <N>` section to `ui-audit-verification.md` for each loop rather than overwriting — preserve the full audit trail.

5. **When verdict is PASS**, write `.ui-audit/ui-audit-summary.md`:

```markdown
# UI Audit — Summary
Generated: <timestamp>
Project: <project-name>

## Overview
- **Issues diagnosed:** <count>
- **Issues fixed:** <count> | **Improved:** <count>
- **Remaining for future work:** <count>
- **Regressions introduced and resolved:** <count>
- **Verification loops:** <count>

## Aesthetic Direction
<brief description of the design direction applied>

## Key Changes
<bulleted list of the most impactful improvements>

## Files Changed
<full list>

## Remaining Work
<issues marked UNCHANGED — candidates for a future audit pass>

## Reports
- [Diagnosis](ui-audit-diagnosis.md)
- [Redesign](ui-audit-redesign.md)
- [Verification](ui-audit-verification.md)
```

Present the summary to the user. Full details are in the `.ui-audit/` directory.
