# Coding Conventions

**Analysis Date:** 2026-03-26

## Project Nature

This is a Claude Code skill project, not a traditional application. The codebase consists of:
- One skill definition file (Markdown with embedded code blocks)
- Three platform-specific installer scripts (Bash, PowerShell, Node.js)
- Documentation (README, LICENSE)

There is no application runtime code, no build system, and no package manifest. Conventions apply to skill authoring and installer scripting.

## File Inventory

| File | Language | Purpose |
|------|----------|---------|
| `skills/ui-audit/SKILL.md` | Markdown + embedded JS/Bash | Skill definition (the core deliverable) |
| `install.sh` | Bash | macOS/Linux installer |
| `install.ps1` | PowerShell | Windows installer |
| `install.mjs` | Node.js (ESM) | Cross-platform installer |
| `README.md` | Markdown | User-facing documentation |
| `LICENSE` | Text | MIT license |
| `ui-audit-skill-chat.txt` | Text | Development chat log (historical context) |

## Naming Patterns

**Files:**
- Use `kebab-case` for all files: `install.sh`, `install.mjs`, `install.ps1`, `ui-audit-skill-chat.txt`
- Skill definition files use `SKILL.md` (uppercase, Claude Code convention)
- Planning/documentation files use `UPPERCASE.md`: `README.md`, `LICENSE`

**Skill name:**
- The canonical skill name is `ui-audit` (kebab-case, no underscores)
- Use this consistently in all references, directory names, and variables

**Report files (generated at runtime):**
- Prefix with `ui-audit-`: `ui-audit-diagnosis.md`, `ui-audit-redesign.md`, `ui-audit-verification.md`, `ui-audit-summary.md`
- Written to `.ui-audit/` directory in target project root

**Variables:**
- Bash: `UPPER_SNAKE_CASE` for constants (`SKILL_NAME`, `SKILLS_DIR`, `TARGET_DIR`)
- PowerShell: `PascalCase` for variables (`$SkillName`, `$SkillsDir`, `$TargetDir`)
- Node.js: `UPPER_SNAKE_CASE` for constants, `camelCase` for functions (`sourceDir`, `ask()`)

## Code Style

### Bash (`install.sh`)
- Shebang: `#!/usr/bin/env bash`
- Safety: `set -euo pipefail` (strict mode, always)
- Color output via ANSI escape codes with named variables (`RED`, `GREEN`, `YELLOW`, `CYAN`, `NC`)
- Logging functions: `info()`, `ok()`, `warn()`, `fail()` with colored prefixes
- `fail()` calls `exit 1` — use for unrecoverable errors only
- Quote all variable expansions: `"${VARIABLE}"`
- Use `[[ ]]` test syntax (Bash-specific, not POSIX `[ ]`)
- Interactive prompts via `read -rp`

### PowerShell (`install.ps1`)
- `$ErrorActionPreference = "Stop"` at top (equivalent to `set -e`)
- Logging functions: `Write-Info`, `Write-Ok`, `Write-Warn`, `Write-Fail` matching the Bash pattern
- Use `Join-Path` for all path construction (never string concatenation)
- Use `Test-Path` for existence checks
- Pipe to `Out-Null` to suppress unwanted output from `New-Item`

### Node.js (`install.mjs`)
- ESM modules (`.mjs` extension, `import` syntax)
- ANSI color via inline escape codes in helper functions: `cyan()`, `green()`, `yellow()`, `red()`
- Logging functions: `info()`, `ok()`, `warn()`, `fail()` — same pattern as Bash/PowerShell
- `fail()` calls `process.exit(1)`
- Use Node.js built-in modules only (`fs`, `path`, `os`, `url`, `readline`) — no external dependencies
- Async `main()` function pattern with top-level `main()` call
- Use `existsSync`, `mkdirSync`, `cpSync`, `rmSync` (sync APIs, not async) — appropriate for a short-lived CLI script

### SKILL.md (Markdown)
- Frontmatter block with `name` and `description` fields (YAML between `---` delimiters)
- Sections organized by workflow phase with `## Phase N: NAME` headings
- Embedded code blocks use fenced syntax with language identifiers: ` ```bash `, ` ```markdown `, ` ```dot `
- Tables for structured data (report file mapping, audit categories)
- Embedded Node.js scripts for dependency checking (runs inline via `node -e`)
- Report templates use pipe-delimited markdown tables

## Installer Parity Convention

All three installers follow the **same logical flow** and produce **identical user-facing output**. When modifying installer behavior:

1. Header banner with skill name
2. Locate source directory (find `SKILL.md`)
3. Create `~/.claude/skills/` if needed
4. Check for existing installation, prompt to overwrite
5. Copy files to target
6. Verify `SKILL.md` exists in target
7. Print success message with usage instructions

**Any change to one installer must be replicated across all three.** The user experience must be identical regardless of platform.

## Documentation Standards

**README.md:**
- Structured with clear section hierarchy: What / How / Dependencies / Installation / Usage / Output / Categories / License
- Installation instructions for all three platforms
- Usage examples include both slash-command and natural language invocations
- Tables for structured information (dependencies, output files, audit categories)
- No badges, no screenshots (skill is CLI-only)

**SKILL.md:**
- Step 0 (dependency check) is mandatory and runs before any phase
- Each phase specifies which external skill to invoke
- Report templates are embedded directly in the skill definition
- Graphviz `dot` diagram documents the workflow visually
- Instructions are written for Claude (the AI), not for a human developer

## Import Organization (Node.js)

Order in `install.mjs`:
1. Node.js built-in modules (`fs`, `path`, `os`, `url`, `readline`)
2. No external dependencies — zero `node_modules`

## Error Handling

**Pattern across all installers:**
- Fail fast on missing `SKILL.md` (the one required file)
- Graceful handling of existing installations (prompt, don't overwrite silently)
- Post-copy verification step (check target has `SKILL.md`)
- `fail()` function provides colored error output and exits with code 1

**SKILL.md error handling:**
- Dependency check exits with code 1 if plugins missing — prevents proceeding
- Explicit "STOP here" instructions when dependencies are not satisfied
- Reports persist to disk so context loss mid-workflow is recoverable

## Comments

**When to comment:**
- File header: purpose and usage (all three installers)
- Inline only for non-obvious logic (e.g., "Running from pipe — need to clone or download")
- No JSDoc/TSDoc (scripts are too simple to warrant it)

**Style:**
- Bash: `# Comment` with space after `#`
- PowerShell: `# Comment` with space after `#`
- Node.js: `// Comment` with space after `//`

---

*Convention analysis: 2026-03-26*
