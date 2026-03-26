# Phase 5: Platform Rule Files - Research

**Researched:** 2026-03-26
**Domain:** AI coding assistant rule file formats (Cursor, Windsurf, Codex, Continue.dev)
**Confidence:** HIGH

## Summary

Phase 5 creates four static markdown files — one per AI coding platform — that teach each platform's AI assistant to run the ui-audit three-phase workflow. These are pure authoring tasks: no build step, no compilation, no runtime code. The challenge is adapting the 13,144-character SKILL.md workflow description into formats that respect each platform's syntax, frontmatter schema, activation semantics, and size constraints.

Each platform has a distinct file location, frontmatter schema, and activation model. Cursor uses `.mdc` files with `description`/`globs`/`alwaysApply` frontmatter and auto-attaches on glob matches. Windsurf uses `.md` files with a `trigger` field (`always_on`, `glob`, `model_decision`, `manual`) and enforces a hard 12,000-character limit per file. Codex reads `AGENTS.md` at the project root with no frontmatter and a 32 KiB cumulative limit. Continue.dev uses `.md` files with `name`/`globs`/`alwaysApply`/`description` frontmatter.

The critical size constraint: SKILL.md is ~13,144 characters. Windsurf's per-file limit is 12,000 characters. Every platform rule file must be a condensed-but-complete summary of the workflow — not a verbatim copy. The Node.js dependency-check code blocks in SKILL.md (specific to Claude Code's runtime) must be omitted from all platform rule files; those platforms cannot execute inline scripts.

**Primary recommendation:** Author each file as a self-contained plain-markdown workflow guide with the platform's required frontmatter, keeping each under its platform's size limit. No shared base — each file is independently maintained.

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| PLAT-01 | Cursor rule file at `.cursor/rules/ui-audit.mdc` with YAML frontmatter (description, globs for frontend files) | Cursor docs confirm `.mdc` format, frontmatter fields `description`/`globs`/`alwaysApply`, auto-attach on glob match |
| PLAT-02 | Windsurf rule file at `.windsurf/rules/ui-audit.md` in plain markdown (bullets/numbered lists) | Windsurf docs confirm `.windsurf/rules/` path, `trigger` frontmatter, 12,000-char limit per file |
| PLAT-03 | Codex rule file as `AGENTS.md` at project root in plain markdown (under 32 KiB) | OpenAI Codex docs confirm `AGENTS.md` at project root, no frontmatter, 32 KiB cumulative limit |
| PLAT-04 | Continue.dev rule file at `.continue/rules/ui-audit.md` with frontmatter (name, globs, description) | Continue.dev docs confirm `.continue/rules/` path, `name`/`globs`/`alwaysApply`/`description` frontmatter |
</phase_requirements>

## Standard Stack

### Core

No libraries or packages are needed. This phase is pure file authoring.

| File | Location | Format | Size Budget |
|------|----------|--------|-------------|
| `ui-audit.mdc` | `.cursor/rules/ui-audit.mdc` | YAML frontmatter + Markdown | ~500 lines max (soft) |
| `ui-audit.md` | `.windsurf/rules/ui-audit.md` | YAML frontmatter (`trigger`) + Markdown | 12,000 chars hard limit |
| `AGENTS.md` | `AGENTS.md` (project root) | Plain Markdown (no frontmatter) | 32,768 bytes hard limit |
| `ui-audit.md` | `.continue/rules/ui-audit.md` | YAML frontmatter (`name`/`globs`) + Markdown | No documented limit |

### Supporting

| Tool | Purpose | When to Use |
|------|---------|-------------|
| `wc -m` | Verify character counts before committing | Before finalizing Windsurf file |
| `wc -c` | Verify byte counts | Before finalizing Codex AGENTS.md |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| One condensed workflow per file | Include ALL SKILL.md content verbatim | Windsurf hard limit is 12,000 chars; SKILL.md is 13,144 chars — doesn't fit |
| Separate files per platform | Shared template with platform postprocessing | No build tooling in this project; direct authoring is simpler and matches zero-dependency constraint |

**Installation:** Not applicable — these are static files committed to the repository.

## Architecture Patterns

### Recommended Project Structure

```
.cursor/
└── rules/
    └── ui-audit.mdc          # PLAT-01: Cursor auto-attach rule

.windsurf/
└── rules/
    └── ui-audit.md           # PLAT-02: Windsurf glob-triggered rule

AGENTS.md                      # PLAT-03: Codex project-root instructions

.continue/
└── rules/
    └── ui-audit.md           # PLAT-04: Continue.dev glob rule
```

### Pattern 1: Cursor MDC Auto-Attach Rule

**What:** `.mdc` file with YAML frontmatter; auto-attaches when any frontend file is opened
**When to use:** Cursor IDE only — `.mdc` extension is Cursor-specific
**Example:**
```markdown
---
description: "UI/UX audit workflow — diagnose, redesign, verify against 99 UX rules"
alwaysApply: false
globs: ["**/*.tsx", "**/*.jsx", "**/*.vue", "**/*.svelte", "**/*.html", "src/**/*.ts", "src/**/*.js"]
---

# UI Audit Workflow

Run a three-phase audit: diagnose issues, redesign with intention, verify no regressions.
...
```
Source: https://cursor.com/docs/context/rules

### Pattern 2: Windsurf Glob-Triggered Rule

**What:** `.md` file with `trigger: glob` frontmatter; Cascade attaches it when editing frontend files
**When to use:** Windsurf IDE only — trigger field is Windsurf-specific
**Example:**
```markdown
---
trigger: glob
globs: "**/*.{tsx,jsx,vue,svelte,html,css,scss}"
---

# UI Audit — Diagnose, Redesign, Verify

...
```
Source: https://docs.windsurf.com/windsurf/cascade/memories

**Size discipline:** Windsurf truncates content beyond 12,000 characters. The file MUST be authored to fit. SKILL.md at ~13,144 chars exceeds this — content must be condensed. Omit the Node.js dependency-check scripts (Claude Code-specific), omit the Graphviz diagram, and condense report templates to column-header examples rather than full dummy rows.

### Pattern 3: Codex AGENTS.md

**What:** Plain markdown at project root, no frontmatter. Codex reads it on every session.
**When to use:** OpenAI Codex CLI only — `AGENTS.md` is a Codex convention
**Example:**
```markdown
# UI Audit — Diagnose, Redesign, Verify

This file instructs Codex to run the structured three-phase UI/UX audit workflow...

## Phase 1: DIAGNOSE
...
```
Source: https://developers.openai.com/codex/guides/agents-md

**Size discipline:** 32,768 bytes combined from git root to current directory. A single AGENTS.md under 32 KiB is safe. SKILL.md at 13,192 bytes is well under the limit — AGENTS.md can be comprehensive.

**Conflict risk:** An `AGENTS.md` at the project root of the ui-audit-skill repo will be read by Codex when a developer works on the tool itself. This is acceptable behavior — it serves dual purpose (tool instructions for users AND context for contributors). The file should be written to be useful in both contexts.

### Pattern 4: Continue.dev Rule

**What:** `.md` file with `name`/`globs`/`alwaysApply`/`description` frontmatter in `.continue/rules/`
**When to use:** Continue.dev VS Code/JetBrains extension
**Example:**
```markdown
---
name: UI Audit
globs: ["**/*.tsx", "**/*.jsx", "**/*.vue", "**/*.svelte", "**/*.html", "src/**/*.ts"]
alwaysApply: false
description: "Three-phase UI/UX audit: diagnose against 99 rules, redesign, verify regressions"
---

# UI Audit — Diagnose, Redesign, Verify

...
```
Source: https://docs.continue.dev/customize/deep-dives/rules

**Note:** `name` is required in Continue.dev frontmatter (unlike Cursor where it is optional).

### Anti-Patterns to Avoid

- **Including Claude Code-specific Node.js scripts:** The inline `node -e "..."` dependency check scripts in SKILL.md use `~/.claude/settings.json` — meaningless on other platforms. Omit entirely.
- **Verbatim SKILL.md copy for Windsurf:** Will be truncated at 12,000 chars, cutting off Phase 3 and the summary. Must be a deliberate condensed version.
- **Using `.cursorrules` (root-level legacy format):** Deprecated in Cursor 2025 per REQUIREMENTS.md "Out of Scope" — do not use this format.
- **Using `.windsurfrules` (legacy single-file format):** Pre-Wave 8 Windsurf format; the new `.windsurf/rules/*.md` system is current.
- **Frontmatter on AGENTS.md:** Codex does not use frontmatter — adding YAML frontmatter to AGENTS.md will appear as raw text in the instruction context.
- **Missing `name` field in Continue.dev:** `name` is required; without it the rule may not display correctly in the UI.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Size enforcement | Custom script to truncate content | Author to fit from the start | One-time authoring task; adding tooling adds complexity with no ongoing benefit |
| Platform detection | Script to detect which IDE is running | Ship all four files | Users commit the files that apply to them; no runtime detection needed |
| Shared template | Base file + platform postprocessor | Four independent files | No build step; each file serves different syntax/semantics |

**Key insight:** Platform rule files are purely static documents. The "logic" lives in the workflow description text, not in any code. All four files are independently authored, committed to the repo, and consumed verbatim by each platform's AI runtime.

## Runtime State Inventory

> Omitted — this is a greenfield file-creation phase with no renames or migrations.

## Common Pitfalls

### Pitfall 1: Windsurf Character Limit Truncation

**What goes wrong:** SKILL.md is 13,144 chars; Windsurf silently truncates at 12,000. Phase 3 instructions and the summary report template get cut off, so Cascade only knows about Phase 1 and Phase 2.
**Why it happens:** Authors copy SKILL.md verbatim without checking the limit.
**How to avoid:** Author the Windsurf file to ~11,500 chars maximum (leaving 500-char buffer). Verify with `wc -m .windsurf/rules/ui-audit.md` before committing.
**Warning signs:** `wc -m` output > 12000.

### Pitfall 2: AGENTS.md Dual-Context Conflict

**What goes wrong:** AGENTS.md at the project root is read by Codex when developers work ON the ui-audit tool itself (not just when users install it in their projects). This causes Codex to follow ui-audit workflow instructions when trying to modify the tool's Go source code.
**Why it happens:** Codex reads AGENTS.md from the git root, not from a user-configured location.
**How to avoid:** Write AGENTS.md to be context-neutral for both use cases: "When working on a frontend codebase, run the ui-audit workflow. When working on the ui-audit-skill repo itself, this file documents the audit workflow the tool implements."
**Warning signs:** Codex starts running an audit workflow when asked to edit `cmd/` or `internal/` Go files.

### Pitfall 3: Missing `name` in Continue.dev Frontmatter

**What goes wrong:** Rule loads but does not display a title in the Continue.dev UI; harder to manage.
**Why it happens:** Cursor does not require `name`; developers familiar with Cursor forget it's required in Continue.dev.
**How to avoid:** Always include `name: UI Audit` in Continue.dev frontmatter.
**Warning signs:** Rule appears in UI without a label or as "Untitled Rule".

### Pitfall 4: Cursor `.mdc` vs `.md` Extension Confusion

**What goes wrong:** Rule file authored with `.md` extension works, but `.mdc` extension is the convention and provides frontmatter capabilities in the Cursor editor UI.
**Why it happens:** Cursor supports both; developers use `.md` by habit.
**How to avoid:** Use `.mdc` extension for Cursor as specified in PLAT-01. Both work, but `.mdc` signals intent and is the community standard.
**Warning signs:** File saved as `.cursor/rules/ui-audit.md` instead of `.cursor/rules/ui-audit.mdc`.

### Pitfall 5: Frontend Glob Coverage Gap

**What goes wrong:** Glob patterns cover `.tsx`/`.vue` but miss plain HTML projects, CSS-only files, or Wails/Tauri frontend directories.
**Why it happens:** Rules are written with React/Vue in mind and miss the full framework matrix from SKILL.md Phase 1.
**How to avoid:** Use a glob set that covers all frameworks detected in Phase 1: `*.tsx`, `*.jsx`, `*.vue`, `*.svelte`, `*.html`, `*.css`, `*.scss`, `src/**/*.ts`, `src/**/*.js`. For Cursor/Continue.dev, express as an array. For Windsurf, use brace expansion: `**/*.{tsx,jsx,vue,svelte,html,css,scss}`.
**Warning signs:** Rule does not activate when opening a `.vue` or `.html` file.

## Code Examples

### Cursor MDC Frontmatter (Verified Format)
```markdown
---
description: "Three-phase UI/UX audit: diagnose issues, redesign with intention, verify no regressions"
alwaysApply: false
globs: ["**/*.tsx", "**/*.jsx", "**/*.vue", "**/*.svelte", "**/*.html", "**/*.css", "**/*.scss", "src/**/*.ts"]
---
```
Source: https://cursor.com/docs/context/rules

### Windsurf Glob-Trigger Frontmatter (Verified Format)
```markdown
---
trigger: glob
globs: "**/*.{tsx,jsx,vue,svelte,html,css,scss}"
---
```
Source: https://docs.windsurf.com/windsurf/cascade/memories

### Continue.dev Frontmatter (Verified Format)
```markdown
---
name: UI Audit
globs: ["**/*.tsx", "**/*.jsx", "**/*.vue", "**/*.svelte", "**/*.html", "**/*.css", "src/**/*.ts"]
alwaysApply: false
description: "Three-phase UI/UX audit: diagnose, redesign, verify against 99 UX rules"
---
```
Source: https://docs.continue.dev/customize/deep-dives/rules

### AGENTS.md Header (Verified Format — No Frontmatter)
```markdown
# UI Audit — Diagnose, Redesign, Verify

When working on a frontend codebase, run this structured three-phase workflow...
```
Source: https://developers.openai.com/codex/guides/agents-md

### Windsurf Size Verification
```bash
wc -m .windsurf/rules/ui-audit.md
# Must be < 12000
```

### Codex Size Verification
```bash
wc -c AGENTS.md
# Must be < 32768
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `.cursorrules` at project root | `.cursor/rules/*.mdc` directory | Cursor 2025 | Per-rule granularity, glob auto-attach |
| `.windsurfrules` single file | `.windsurf/rules/*.md` directory | Windsurf Wave 8 | GUI editor, per-rule files |
| No Codex standard | `AGENTS.md` at project root | OpenAI Codex launch 2025 | Convention adopted broadly |

**Deprecated/outdated:**
- `.cursorrules` (root-level): Deprecated in Cursor 2025 — project REQUIREMENTS.md explicitly lists it as Out of Scope
- `.windsurfrules`: Pre-Wave 8 Windsurf format — superseded by `.windsurf/rules/*.md`

## Open Questions

1. **AGENTS.md dual-purpose wording**
   - What we know: Codex reads AGENTS.md from git root; the ui-audit-skill repo root will have one
   - What's unclear: Whether a developer using Codex to work ON the tool will find the file disruptive
   - Recommendation: Open the file with a brief preamble: "This file documents the ui-audit workflow. When working on a frontend codebase that has installed ui-audit, use this workflow. When working on the ui-audit-skill repository itself, this file is the canonical workflow reference."

2. **Continue.dev `alwaysApply` vs glob-only behavior**
   - What we know: `alwaysApply: false` with globs means the rule attaches when matching files are in context
   - What's unclear: Whether `alwaysApply: undefined` (omitting the field) behaves identically or differently
   - Recommendation: Explicitly set `alwaysApply: false` to avoid ambiguity — the docs note different behavior when the field is absent vs. false.

## Environment Availability

Step 2.6: SKIPPED — this phase creates only static markdown files. No external tools, services, CLIs, runtimes, or databases are required beyond a text editor and git.

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | None (no test runner for markdown files) |
| Config file | none |
| Quick run command | `wc -m .windsurf/rules/ui-audit.md && wc -c AGENTS.md` |
| Full suite command | Manual review against per-platform specification checklist |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| PLAT-01 | `.cursor/rules/ui-audit.mdc` exists with valid frontmatter and frontend globs | smoke | `test -f .cursor/rules/ui-audit.mdc && head -6 .cursor/rules/ui-audit.mdc` | ❌ Wave 0 |
| PLAT-02 | `.windsurf/rules/ui-audit.md` exists and is under 12,000 chars | smoke | `test -f .windsurf/rules/ui-audit.md && wc -m .windsurf/rules/ui-audit.md` | ❌ Wave 0 |
| PLAT-03 | `AGENTS.md` exists at project root and is under 32,768 bytes | smoke | `test -f AGENTS.md && wc -c AGENTS.md` | ❌ Wave 0 |
| PLAT-04 | `.continue/rules/ui-audit.md` exists with `name` frontmatter field | smoke | `test -f .continue/rules/ui-audit.md && grep -q "^name:" .continue/rules/ui-audit.md` | ❌ Wave 0 |

All four tests are shell one-liners; no test framework needed. They verify existence, size constraints, and required frontmatter fields.

### Sampling Rate
- **Per task commit:** Run the smoke test for the file just created
- **Per wave merge:** Run all four smoke tests
- **Phase gate:** All four smoke tests green before `/gsd:verify-work`

### Wave 0 Gaps

- [ ] `.cursor/rules/ui-audit.mdc` — covers PLAT-01
- [ ] `.windsurf/rules/ui-audit.md` — covers PLAT-02
- [ ] `AGENTS.md` — covers PLAT-03
- [ ] `.continue/rules/ui-audit.md` — covers PLAT-04

*(All four files are the deliverables themselves — no pre-existing test infrastructure exists for them)*

## Sources

### Primary (HIGH confidence)
- https://cursor.com/docs/context/rules — Cursor official docs: frontmatter fields, rule types, glob auto-attach
- https://docs.windsurf.com/windsurf/cascade/memories — Windsurf official docs: `trigger` field, `glob` mode, 12,000-char limit
- https://developers.openai.com/codex/guides/agents-md — OpenAI Codex official docs: AGENTS.md discovery, 32 KiB limit, no frontmatter
- https://docs.continue.dev/customize/deep-dives/rules — Continue.dev official docs: `name`/`globs`/`alwaysApply` frontmatter

### Secondary (MEDIUM confidence)
- https://dev.to/yardenporat/codium-windsurf-ide-rules-file-1hn9 — Windsurf legacy vs. current format comparison (Wave 8 change)
- https://forum.cursor.com/t/my-best-practices-for-mdc-rules-and-troubleshooting/50526 — Community verified: `.mdc` extension convention, rule type matrix
- https://agentsmd.net/ — Codex AGENTS.md examples and best practices

### Tertiary (LOW confidence)
- WebSearch results confirming 12,000-char Windsurf limit (multiple sources agree; official docs confirm)

## Metadata

**Confidence breakdown:**
- Cursor format: HIGH — verified against official docs + community forum
- Windsurf format: HIGH — verified against official docs; char limit confirmed by multiple sources
- Codex AGENTS.md: HIGH — verified against OpenAI official developer docs
- Continue.dev format: HIGH — verified against official Continue.dev docs
- Size constraints: HIGH — byte-counted SKILL.md directly (`wc -c`/`wc -m`); compared to documented limits

**Research date:** 2026-03-26
**Valid until:** 2026-06-26 (90 days — these platform formats change infrequently; Cursor deprecated `.cursorrules` ~12 months after introduction)
