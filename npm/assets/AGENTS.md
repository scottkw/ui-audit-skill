# UI Audit — Diagnose, Redesign, Verify

> **Context:** This file documents the ui-audit three-phase workflow. When working on a frontend codebase that has installed ui-audit, follow this workflow to audit and improve the UI. When working on the ui-audit-skill repository itself, this file is the canonical workflow reference — do not run the audit against the tool's own Go/Markdown source.

This is a structured three-phase UI/UX improvement cycle. Each phase writes a persistent report to `.ui-audit/` so findings survive across sessions and context resets.

## Report Directory

Create the output directory before starting any phase:

```bash
mkdir -p .ui-audit
```

Suggest the user add `.ui-audit/` to `.gitignore` unless they want to track reports in version control.

| Phase | File | Purpose |
|-------|------|---------|
| 1 | `.ui-audit/ui-audit-diagnosis.md` | Full audit findings — the source of truth for Phases 2 and 3 |
| 2 | `.ui-audit/ui-audit-redesign.md` | What was changed, why, and the aesthetic direction taken |
| 3 | `.ui-audit/ui-audit-verification.md` | Before/after comparison and regression check |
| — | `.ui-audit/ui-audit-summary.md` | Final roll-up written after Phase 3 completes cleanly |

**These files are critical.** Phase 3 reads `ui-audit-diagnosis.md` to compare against. If context is lost mid-workflow, re-read the reports from disk to restore state.

## Phase 1: DIAGNOSE

### Step 1: Detect the Stack

Scan the project for framework markers:

- `package.json` — React, Vue, Svelte, Next.js, Nuxt, Angular, SvelteKit, etc.
- `wails.json` or `go.mod` with Wails import — Go + web frontend (Wails)
- `tauri.conf.json` — Tauri (Rust + web frontend)
- `electron-builder.yml` or `main.js` with electron imports — Electron
- `pubspec.yaml` — Flutter
- `*.xcodeproj` / SwiftUI files — native iOS/macOS
- Plain HTML/CSS/JS — no framework

Detection priority order: Tauri > Wails > Flutter > SwiftUI > package.json (Electron > React > Vue > Svelte) > Plain HTML > Unknown.

### Step 2: Locate UI Source Files

Find components, pages, stylesheets, and assets. Typical locations:

- `src/`, `frontend/src/`, `app/`, `pages/`, `components/`
- CSS/SCSS/Tailwind config files
- Theme or design token files

### Step 3: Run the Audit

Evaluate the codebase against all ten priority categories:

| Priority | Category | What to Check |
|----------|----------|---------------|
| 1 | Accessibility | Contrast ratios (4.5:1 text, 3:1 UI), focus states visible on all interactive elements, keyboard navigation (Tab/Enter/Escape/Arrow), aria-labels on icon buttons, alt text on images |
| 2 | Touch & Interaction | Minimum 44×44px touch targets, 8px+ spacing between targets, loading feedback for async actions, no hover-only interactions |
| 3 | Performance | Modern image formats (WebP/AVIF), lazy loading below fold, no cumulative layout shift (CLS), code splitting for large bundles |
| 4 | Style Selection | Consistent icon set (no mixing libraries), no emoji-as-icons in production UI, unified border-radius and shadow system |
| 5 | Layout & Responsive | Mobile-first CSS, viewport meta tag present, no horizontal scroll at 320px, fluid grids not fixed-width |
| 6 | Typography & Color | Modular type scale, line-height 1.4–1.6 for body, semantic color tokens (not hardcoded hex), sufficient color contrast |
| 7 | Animation | Duration 150–400ms for transitions, transform/opacity only (no layout-triggering), `prefers-reduced-motion` media query respected |
| 8 | Forms & Feedback | Visible labels (not placeholder-only), inline error messages below fields, empty state designs, real-time validation feedback |
| 9 | Navigation | Back navigation works as expected, deep linking supported, max 5 items in primary navigation |
| 10 | Charts & Data | Chart legends present, tooltips on data points, colorblind-safe palettes, accessible table fallbacks |

### Step 4: Search for Design System Recommendations

If the ui-ux-pro-max search tool is available, run:

```bash
python3 <path-to-ui-ux-pro-max>/scripts/search.py "<app-purpose-keywords>" --design-system
```

This provides color palette, font pairing, and style recommendations tailored to the app's purpose.

### Step 5: Write the Diagnosis Report

Write `.ui-audit/ui-audit-diagnosis.md` with this exact structure:

```markdown
# UI Audit — Diagnosis Report
Generated: <ISO 8601 timestamp>
Project: <project-name>
Stack: <detected framework(s)>

## Summary
- **Total issues found:** <count>
- **Critical:** <count> | **High:** <count> | **Medium:** <count> | **Low:** <count>

## Design System Recommendation
<output from --design-system search, or "Not run" if tool unavailable>

## Findings by Priority

### P1: Accessibility (CRITICAL)
| # | Rule | File | Line | Current | Required | Severity |
|---|------|------|------|---------|----------|----------|
| 1 | color-contrast | src/App.tsx | 42 | 3.2:1 | 4.5:1 | CRITICAL |

### P2: Touch & Interaction (CRITICAL)
| # | Rule | File | Line | Current | Required | Severity |
|---|------|------|------|---------|----------|----------|

<repeat for each category with findings — omit empty categories>

## Files Scanned
- src/components/Button.tsx
- src/pages/Home.tsx
<list all files reviewed>
```

### Step 6: Present Summary to User

Present the count summary (not the full report — it's on disk). Ask which areas to address in Phase 2.

---

## Phase 2: REDESIGN

**Before starting:** Read `.ui-audit/ui-audit-diagnosis.md` to load the full findings. Do not rely on conversation context alone.

### Step 1: Scope the Work

Based on user selection from Phase 1, identify which components and pages to redesign. Do not try to address everything at once — focus on the highest-impact areas (P1 and P2 issues first, then user-selected scope).

### Step 2: Establish Aesthetic Direction

Before writing code, define the design direction. Use the design thinking process:

- **Purpose and audience:** What does this app do, and for whom?
- **Bold aesthetic tone:** Choose a specific, memorable direction — not "clean and modern" (generic), but something like "data-forward with warm ochre accents" or "editorial minimalism with generous whitespace"
- **Constraints:** Existing framework, component library, brand guidelines, what must not change
- **Memorability:** What single visual signature makes this design identifiable?

### Step 3: Implement Changes

Write production-grade code that:

- Fixes the diagnosed issues from Phase 1
- Elevates visual quality with a clear design point-of-view
- Maintains existing functionality — this is a UI improvement, not a rewrite
- Uses the project's existing framework and tooling

### Step 4: Preserve Non-UI Code

Do NOT refactor business logic, change routing, restructure directories, or alter anything outside UI scope. Touch only what is necessary for the UI improvement.

### Step 5: Write the Redesign Report

Write `.ui-audit/ui-audit-redesign.md` with this exact structure:

```markdown
# UI Audit — Redesign Report
Generated: <ISO 8601 timestamp>

## Aesthetic Direction
- **Tone:** <chosen direction, e.g., "refined minimalist with warm accents">
- **Rationale:** <why this fits the app's purpose and audience>

## Issues Addressed
| Diagnosis # | Rule | Action Taken |
|-------------|------|-------------|
| P1-1 | color-contrast | Updated palette — all text now 4.8:1+ |
| P2-3 | touch-target-size | Increased button min-height to 44px |

## Files Changed
| File | Change Summary |
|------|---------------|
| src/components/Button.tsx | Increased padding, added focus ring, updated colors |
| src/styles/theme.ts | New semantic color tokens, type scale |

## Design Decisions
<brief notes on non-obvious choices — e.g., why a certain font pairing, why dark vs. light, why a specific spacing system>
```

---

## Phase 3: VERIFY

**Before starting:** Read both `.ui-audit/ui-audit-diagnosis.md` and `.ui-audit/ui-audit-redesign.md` to load full context.

### Step 1: Re-Audit Changed Components

Run the same P1–P10 audit from Phase 1 against only the components that were modified in Phase 2. Look for both the original issues (should be fixed) and any new issues introduced.

### Step 2: Check for Regressions

Specifically verify:

- **Accessibility not degraded:** Contrast ratios still meet minimums, focus styles still visible, keyboard navigation still works
- **Touch targets still meet minimums:** No buttons or links below 44px after layout changes
- **No new performance issues:** No large unoptimized images introduced, no layout shift from new elements
- **Animation respects reduced-motion:** Any new animations honor `prefers-reduced-motion`
- **Forms still have proper labels and error handling:** Label/input associations not broken

### Step 3: Write the Verification Report

Write `.ui-audit/ui-audit-verification.md` with this exact structure:

```markdown
# UI Audit — Verification Report
Generated: <ISO 8601 timestamp>

## Before / After Comparison
| Diagnosis # | Rule | Severity | Status | Notes |
|-------------|------|----------|--------|-------|
| P1-1 | color-contrast | CRITICAL | FIXED | Now 4.8:1 (was 3.2:1) |
| P1-2 | focus-states | CRITICAL | FIXED | 2px ring added to all interactive elements |
| P2-1 | touch-target-size | CRITICAL | FIXED | Min 44px on all buttons |
| P5-3 | horizontal-scroll | HIGH | UNCHANGED | Not in scope for this pass |
| P7-1 | duration-timing | MEDIUM | REGRESSED | New animation is 600ms, should be ≤400ms |

## Score
- **Issues in scope:** <count>
- **Fixed:** <count>
- **Improved:** <count>
- **Unchanged:** <count>
- **Regressed:** <count>

## Regressions (if any)
<detail each regression with file, line, what went wrong, and how to fix>

## New Issues Introduced
<any issues not in the original diagnosis that the redesign created>

## Verdict
**PASS** — no regressions, safe to finalize.
**FAIL** — regressions found, loop back to Phase 2.
```

### Step 4: Handle FAIL Verdict

If verdict is FAIL: fix the regressions (loop back to Phase 2), then re-verify. Append a `## Re-verification <N>` section to `ui-audit-verification.md` for each loop iteration rather than overwriting. This preserves the full audit trail.

### Step 5: Handle PASS Verdict

When verdict is PASS, write `.ui-audit/ui-audit-summary.md`:

```markdown
# UI Audit — Summary
Generated: <ISO 8601 timestamp>
Project: <project-name>

## Overview
- **Issues diagnosed:** <count>
- **Issues fixed:** <count>
- **Issues improved:** <count>
- **Remaining for future work:** <count>
- **Regressions introduced and resolved:** <count>
- **Verification loops:** <count>

## Aesthetic Direction
<brief description of the design direction applied>

## Key Changes
<bulleted list of the most impactful improvements>

## Files Changed
<full list of all modified files>

## Remaining Work
<issues marked UNCHANGED — candidates for a future audit pass>

## Reports
- [Diagnosis](ui-audit-diagnosis.md)
- [Redesign](ui-audit-redesign.md)
- [Verification](ui-audit-verification.md)
```

Present the summary to the user. The full details are in the `.ui-audit/` directory.

---

## Invocation

The workflow can be run in full or per-phase:

- **Full workflow:** "Run the three-phase UI audit" / "Audit my UI" / "Diagnose and fix my UI issues"
- **Phase 1 only:** "Just diagnose my UI, don't change anything" — runs DIAGNOSE, writes `ui-audit-diagnosis.md`
- **Phase 2 only:** "Redesign based on existing diagnosis" — reads `ui-audit-diagnosis.md` if it exists, runs REDESIGN, writes `ui-audit-redesign.md`
- **Phase 3 only:** "Verify changes against original diagnosis" — reads prior reports, runs VERIFY, writes `ui-audit-verification.md`
