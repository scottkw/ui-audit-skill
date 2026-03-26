# Architecture

**Analysis Date:** 2026-03-26

## Pattern Overview

**Overall:** Orchestration skill using a prompt-as-code architecture. The entire application logic lives in a single markdown file (`SKILL.md`) that Claude Code interprets at runtime. No compiled code, no server, no runtime dependencies beyond Claude Code itself.

**Key Characteristics:**
- Pure prompt engineering -- all workflow logic is encoded as structured markdown instructions in `SKILL.md`
- Plugin chaining -- orchestrates two external Claude Code plugins (ui-ux-pro-max, frontend-design) rather than containing its own design intelligence
- Disk-based state persistence -- phases communicate via markdown report files in `.ui-audit/`, not in-memory state
- Stateless invocation -- each phase reads prior reports from disk, making the workflow resilient to context window resets

## Layers

**Orchestration Layer (SKILL.md):**
- Purpose: Defines the three-phase workflow, dependency checks, framework detection, phase instructions, and report templates
- Location: `skills/ui-audit/SKILL.md`
- Contains: All workflow logic, report schemas, invocation patterns, dependency auto-install instructions
- Depends on: Claude Code skill system, ui-ux-pro-max plugin, frontend-design plugin
- Used by: Claude Code runtime when `/ui-audit` is invoked

**Installation Layer (install scripts):**
- Purpose: Copy `SKILL.md` into the user's `~/.claude/skills/ui-audit/` directory
- Location: `install.sh`, `install.ps1`, `install.mjs`
- Contains: Platform-specific file copy logic with overwrite protection and verification
- Depends on: Nothing (self-contained scripts)
- Used by: End users during initial setup

**Report Layer (runtime output):**
- Purpose: Persistent state between phases; the shared "memory" of the audit workflow
- Location: `.ui-audit/` in the target project directory (created at runtime)
- Contains: `ui-audit-diagnosis.md`, `ui-audit-redesign.md`, `ui-audit-verification.md`, `ui-audit-summary.md`
- Depends on: Orchestration layer (defines the report schemas)
- Used by: Each subsequent phase reads prior reports to maintain continuity

## Data Flow

**Full Three-Phase Workflow:**

1. **Step 0 -- Dependency Check:** `SKILL.md` instructs Claude to run an inline Node.js script that reads `~/.claude/settings.json` and checks `enabledPlugins` for both `ui-ux-pro-max@ui-ux-pro-max-skill` and `frontend-design@claude-plugins-official`. If missing, halts and guides user through installation.
2. **Step 1 -- Framework Detection:** Claude scans the target project for framework markers (`package.json`, `wails.json`, `tauri.conf.json`, `pubspec.yaml`, `*.xcodeproj`, etc.) and locates UI source files.
3. **Phase 1 -- DIAGNOSE:** Claude invokes the `ui-ux-pro-max` skill. Audits UI against 10 priority categories (99 rules). Optionally runs `search.py --design-system`. Writes findings to `.ui-audit/ui-audit-diagnosis.md`.
4. **User Scoping Gate:** Claude presents summary to user. User selects which areas to address in redesign.
5. **Phase 2 -- REDESIGN:** Claude reads `.ui-audit/ui-audit-diagnosis.md` from disk, then invokes the `frontend-design` skill. Implements production-grade UI fixes with a bold aesthetic direction. Writes `.ui-audit/ui-audit-redesign.md`.
6. **Phase 3 -- VERIFY:** Claude reads both prior reports from disk, then invokes `ui-ux-pro-max` again. Re-audits changed components for regressions. Writes `.ui-audit/ui-audit-verification.md`.
7. **Regression Loop:** If verification verdict is FAIL, loops back to Phase 2 (redesign fixes regressions), then re-verifies. Appends `## Re-verification <N>` sections rather than overwriting.
8. **Finalization:** On PASS verdict, writes `.ui-audit/ui-audit-summary.md` with roll-up statistics and links to all reports.

**State Management:**
- No in-memory state. All inter-phase communication happens through markdown files on disk in `.ui-audit/`.
- Each phase explicitly reads prior reports from disk before starting (instruction in `SKILL.md`: "Read `.ui-audit/ui-audit-diagnosis.md` to load the full findings. Do not rely on conversation context alone.").
- This design survives context window compression, long sessions, and session restarts.

**Dependency Installation Flow:**

1. Inline Node.js script reads `~/.claude/settings.json`
2. Checks `settings.enabledPlugins` for both required plugin keys
3. If ui-ux-pro-max missing: registers custom marketplace (`extraKnownMarketplaces`) by writing to `settings.json`, then prompts user to run `/plugin install`
4. If frontend-design missing: prompts user to run `/plugin install` (already in official marketplace)
5. After install, user must run `/skills` to reload, then re-invoke `/ui-audit`

## Key Abstractions

**Skill as Prompt:**
- Purpose: The entire application is a markdown document that Claude Code interprets as behavioral instructions
- Examples: `skills/ui-audit/SKILL.md`
- Pattern: Structured markdown with embedded code blocks (bash, Node.js) that Claude executes inline. No separate runtime.

**Report as State:**
- Purpose: Markdown reports serve as the persistence layer between phases
- Examples: `.ui-audit/ui-audit-diagnosis.md`, `.ui-audit/ui-audit-redesign.md`, `.ui-audit/ui-audit-verification.md`, `.ui-audit/ui-audit-summary.md`
- Pattern: Structured markdown with tables and headers that both humans and Claude can parse. Reports include enough schema detail (column names, section headers) that Claude can reliably extract data in later phases.

**Plugin as Capability:**
- Purpose: External plugins provide the actual design intelligence and creative generation; this skill only orchestrates
- Examples: `ui-ux-pro-max` (99 UX rules, searchable design database), `frontend-design` (bold aesthetic code generation)
- Pattern: Skill invocation via Claude Code's plugin system. The orchestrator tells Claude which skill to invoke for each phase.

## Entry Points

**Skill Invocation:**
- Location: `skills/ui-audit/SKILL.md`
- Triggers: User types `/ui-audit`, or natural language like "audit my UI", "review the UX", "diagnose and fix my UI issues"
- Responsibilities: Full workflow orchestration from dependency check through final summary

**Targeted Phase Invocation:**
- Location: `skills/ui-audit/SKILL.md` (bottom section)
- Triggers: "Just diagnose my UI, don't change anything" (Phase 1 only), "Redesign this component" (Phase 2 only), "Verify my UI changes" (Phase 3 only)
- Responsibilities: Run a single phase, reading prior reports if they exist

**Installation:**
- Location: `install.sh` (macOS/Linux), `install.ps1` (Windows), `install.mjs` (cross-platform Node.js)
- Triggers: User runs installer manually after cloning the repo
- Responsibilities: Copy `skills/ui-audit/` to `~/.claude/skills/ui-audit/`, verify SKILL.md exists

## Error Handling

**Strategy:** Fail-fast with user guidance. The skill halts at dependency check if plugins are missing and provides exact installation commands.

**Patterns:**
- **Dependency check gate:** Mandatory Step 0 runs every invocation. If plugins are missing, skill provides exact commands and stops. User must restart after installing.
- **Report resilience:** If context is lost mid-workflow, the skill instructs Claude to re-read reports from disk: "If context is lost mid-workflow, re-read the reports from disk to restore state."
- **Regression loop:** Phase 3 can trigger a loop back to Phase 2 on FAIL verdict, with re-verification sections appended (not overwritten) to maintain audit trail.

## Cross-Cutting Concerns

**Logging:** Not applicable -- no runtime logging. Audit trail is maintained through structured markdown reports in `.ui-audit/`.

**Validation:** Dependency validation via inline Node.js script checking `~/.claude/settings.json`. Installation validation via file existence checks in all three installers.

**Authentication:** Not applicable -- no external services. Plugin marketplace registration writes to local `settings.json`.

**Framework Detection:** Auto-detects target project stack by scanning for marker files (`package.json`, `wails.json`, `tauri.conf.json`, `pubspec.yaml`, `*.xcodeproj`, plain HTML/CSS/JS). This determines how Claude approaches the audit.

---

*Architecture analysis: 2026-03-26*
