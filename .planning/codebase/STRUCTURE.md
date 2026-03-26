# Codebase Structure

**Analysis Date:** 2026-03-26

## Directory Layout

```
ui-audit-skill/
├── skills/
│   └── ui-audit/
│       └── SKILL.md        # The entire skill -- all workflow logic, templates, and instructions
├── install.sh              # Bash installer (macOS/Linux)
├── install.ps1             # PowerShell installer (Windows)
├── install.mjs             # Node.js installer (cross-platform)
├── README.md               # User-facing documentation
├── LICENSE                 # MIT license
├── ui-audit-skill-chat.txt # Design conversation transcript (origin story of the skill)
└── .planning/
    └── codebase/           # GSD codebase analysis documents
```

## Directory Purposes

**`skills/ui-audit/`:**
- Purpose: Contains the installable skill artifact
- Contains: Single file -- `SKILL.md`
- Key files: `skills/ui-audit/SKILL.md` -- this IS the application. All orchestration logic, dependency checks, phase instructions, report templates, and invocation patterns live here.

**Root directory:**
- Purpose: Repository scaffolding -- installers, documentation, license
- Contains: Three platform-specific installers, README, license, design transcript
- Key files: `install.sh`, `install.ps1`, `install.mjs`

**`.planning/codebase/`:**
- Purpose: GSD workflow analysis documents
- Contains: Architecture and structure documentation
- Generated: Yes (by GSD mapping)
- Committed: Up to project owner

## Key File Locations

**Entry Points:**
- `skills/ui-audit/SKILL.md`: The skill itself. Claude Code loads this when `/ui-audit` is invoked.

**Configuration:**
- No configuration files. The skill is self-contained. All behavior is defined in `SKILL.md`.

**Core Logic:**
- `skills/ui-audit/SKILL.md`: Lines 1-4 (frontmatter), lines 10-80 (dependency check), lines 81-97 (report directory setup), lines 104-123 (workflow diagram), lines 125-197 (Phase 1 DIAGNOSE), lines 199-247 (Phase 2 REDESIGN), lines 249-331 (Phase 3 VERIFY), lines 335-346 (invocation patterns).

**Installation:**
- `install.sh`: Bash installer -- detects source dir, creates `~/.claude/skills/ui-audit/`, copies files, verifies.
- `install.ps1`: PowerShell equivalent for Windows.
- `install.mjs`: Node.js ESM equivalent for cross-platform use.

**Testing:**
- No test files exist. The skill is a markdown document; testing is done by invoking it against a real project.

## Naming Conventions

**Files:**
- `SKILL.md`: UPPERCASE -- Claude Code skill convention for the skill definition file
- `install.*`: lowercase -- platform-specific installer scripts
- `README.md`, `LICENSE`: standard repository convention

**Directories:**
- `skills/<skill-name>/`: Claude Code convention for skill packaging

## Where to Add New Code

**New Phase or Workflow Step:**
- Add to `skills/ui-audit/SKILL.md`. Follow the existing pattern: section header, skill invocation instruction, numbered steps, report template with markdown table structure.

**New Installer (e.g., Homebrew, npm):**
- Add to root directory alongside existing installers. Follow the pattern in `install.sh`: detect source dir, create target dir, copy, verify.

**New Report Template:**
- Add within `skills/ui-audit/SKILL.md` under the relevant phase section. Add the report to the "Report Directory" table at line 89-96.

**Supporting Scripts:**
- If the skill needs helper scripts (e.g., a custom search tool), add them under `skills/ui-audit/scripts/`. The installers already copy the entire `skills/ui-audit/` directory recursively.

**Documentation:**
- `README.md` for user-facing docs. `.planning/codebase/` for internal analysis.

## Special Directories

**`~/.claude/skills/ui-audit/` (install target, not in repo):**
- Purpose: Where Claude Code loads the skill from at runtime
- Generated: Yes, by running an installer
- Committed: No -- lives in user's home directory

**`.ui-audit/` (runtime output, not in repo):**
- Purpose: Report output directory created in the target project at runtime
- Generated: Yes, by the skill during execution
- Committed: Optional -- skill suggests adding to `.gitignore`
- Contains: `ui-audit-diagnosis.md`, `ui-audit-redesign.md`, `ui-audit-verification.md`, `ui-audit-summary.md`

## Relationship to Claude Code Plugin System

**Installation path:** Repo `skills/ui-audit/SKILL.md` -> installer copies to -> `~/.claude/skills/ui-audit/SKILL.md` -> Claude Code loads on `/skills` or session start.

**Frontmatter contract:** `SKILL.md` begins with YAML frontmatter that Claude Code parses:
```yaml
---
name: ui-audit
description: Use when reviewing, auditing, or improving the UI/UX of an existing application...
---
```

**Plugin dependencies:** The skill checks for two plugins in `~/.claude/settings.json` under `enabledPlugins`:
- `ui-ux-pro-max@ui-ux-pro-max-skill` (custom marketplace)
- `frontend-design@claude-plugins-official` (official marketplace)

**Marketplace registration:** If ui-ux-pro-max is missing, the skill writes to `~/.claude/settings.json` to register the custom marketplace under `extraKnownMarketplaces` before prompting the user to install.

---

*Structure analysis: 2026-03-26*
