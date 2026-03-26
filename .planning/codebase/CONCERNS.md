# Codebase Concerns

**Analysis Date:** 2026-03-26

## Tech Debt

**No validation of settings.json structure before modification:**
- Issue: The dependency check in `skills/ui-audit/SKILL.md` (lines 17-31) reads and parses `~/.claude/settings.json` but assumes the JSON structure is well-formed and that `enabledPlugins` is an object. The marketplace registration code (lines 46-58) reads, modifies, and writes settings.json with no schema validation, no backup, and no error recovery beyond a catch that assumes both plugins are missing.
- Files: `skills/ui-audit/SKILL.md` (Step 0 dependency check, lines 14-78)
- Impact: If `settings.json` has unexpected structure, the skill either silently misdetects plugin status (false negative on `enabledPlugins`) or crashes mid-write, potentially corrupting the file.
- Fix approach: Add a backup step (`cp settings.json settings.json.bak`) before any write. Validate that `settings` is an object after parse. Check that `enabledPlugins` exists and is an object before key lookup. Wrap the write in a try/catch that restores the backup on failure.

**Hardcoded plugin identifiers are fragile:**
- Issue: Plugin presence is checked via exact string keys: `'ui-ux-pro-max@ui-ux-pro-max-skill'` and `'frontend-design@claude-plugins-official'`. These are hardcoded in the inline Node.js snippet in `SKILL.md`. If plugin naming conventions change or the marketplace renames, the check silently fails (reports DEPS_MISSING even when installed).
- Files: `skills/ui-audit/SKILL.md` (lines 26-27)
- Impact: Users get stuck in an install loop if plugin identifiers drift from what the skill expects.
- Fix approach: Extract plugin identifiers to a single location (e.g., constants at the top of the check script). Add a fuzzy fallback that searches for partial matches (e.g., key contains `ui-ux-pro-max`) and warns if an inexact match is found.

**Installer scripts do not verify Claude Code is installed:**
- Issue: All three installers (`install.sh`, `install.ps1`, `install.mjs`) copy files to `~/.claude/skills/` but never check whether Claude Code is actually installed or whether `~/.claude/` is a legitimate Claude Code directory. They will happily create the directory structure on a machine with no Claude Code.
- Files: `install.sh` (line 49), `install.ps1` (line 40-42), `install.mjs` (line 64)
- Impact: Silent non-functional install. User thinks skill is installed but Claude Code may not exist or may use a different config path.
- Fix approach: Check for `~/.claude/settings.json` or the `claude` binary on PATH before proceeding. Warn if Claude Code is not detected.

## Security Considerations

**Skill modifies Claude Code's global settings.json without explicit user consent:**
- Risk: The marketplace registration step in `SKILL.md` (lines 46-58) writes to `~/.claude/settings.json` programmatically. This is a global configuration file that affects all Claude Code sessions. The skill adds an `extraKnownMarketplaces` entry pointing to `nextlevelbuilder/ui-ux-pro-max-skill` on GitHub. While the SKILL.md says "Tell the user what you are about to install," the actual Node.js code block is designed to be executed by Claude automatically. The user may not fully understand that their global Claude Code config is being modified.
- Files: `skills/ui-audit/SKILL.md` (lines 42-58)
- Current mitigation: The SKILL.md instructs Claude to "Tell the user what you are about to install" before running the marketplace registration. The code itself is labeled "idempotent -- safe to re-run."
- Recommendations: (1) Make the settings.json modification require explicit user confirmation via a prompt, not just a notification. (2) Back up settings.json before modifying. (3) Add a comment in SKILL.md that this step modifies a global config file, not a project-local file. (4) Consider whether registering a third-party marketplace should be a manual step the user runs themselves.

**Third-party marketplace registration introduces supply chain risk:**
- Risk: The skill registers `nextlevelbuilder/ui-ux-pro-max-skill` as a trusted marketplace in Claude Code's global config. This GitHub repo is controlled by a third party. If the repo is compromised, renamed, or transfers ownership, the marketplace entry could point to malicious content. Claude Code may load plugins from this marketplace in future sessions.
- Files: `skills/ui-audit/SKILL.md` (lines 53-55)
- Current mitigation: None. The marketplace is registered with a GitHub source reference but no pinning to a specific commit or tag.
- Recommendations: (1) Pin the marketplace reference to a specific commit hash or release tag. (2) Document the trust relationship in README.md so users understand what they are opting into. (3) Consider verifying the repo exists and has expected content before registering.

**Inline Node.js code executed via `node -e` in SKILL.md:**
- Risk: The dependency check and marketplace registration use `node -e "..."` blocks that Claude is instructed to run as bash commands. These are embedded JavaScript strings that read and write to the user's home directory. While they are visible in the SKILL.md source, in practice Claude executes them as part of the skill flow, and users may not review the exact commands being run.
- Files: `skills/ui-audit/SKILL.md` (lines 17-31, 46-58)
- Current mitigation: Code is visible in the open-source SKILL.md file.
- Recommendations: (1) Move the Node.js logic to a standalone script file (e.g., `scripts/check-deps.mjs`) so it can be reviewed, tested, and audited independently. (2) This also makes the SKILL.md cleaner and the logic unit-testable.

## Fragile Areas

**SKILL.md is the entire product -- single point of failure:**
- Files: `skills/ui-audit/SKILL.md`
- Why fragile: The entire skill logic, dependency checking, workflow orchestration, report templates, and invocation handling are in one 347-line markdown file. Any edit risks breaking the workflow. There are no tests, no linting, and no way to validate the skill works short of running it end-to-end manually.
- Safe modification: Read the entire file before making changes. Test each phase independently after changes. The inline Node.js snippets are particularly sensitive -- a missing quote or bracket breaks the dependency check silently.
- Test coverage: Zero. No automated tests exist for any part of this project.

**Dependency on two external plugins with no version pinning:**
- Files: `skills/ui-audit/SKILL.md` (lines 26-27, 53-55)
- Why fragile: The skill depends on `ui-ux-pro-max` and `frontend-design` plugins but specifies no version constraints. If either plugin changes its API, removes features, or changes its skill interface, the ui-audit workflow breaks with no clear error message.
- Safe modification: Before upgrading either dependency, test the full three-phase workflow. There is no compatibility matrix or changelog tracking.
- Test coverage: None. No integration tests verify plugin compatibility.

**Report file paths are hardcoded with no collision handling:**
- Files: `skills/ui-audit/SKILL.md` (lines 89-96)
- Why fragile: Reports are written to `.ui-audit/ui-audit-diagnosis.md`, `.ui-audit/ui-audit-redesign.md`, etc. If a user runs the skill multiple times, previous reports are overwritten with no backup or versioning. Phase 3 reads Phase 1's report from disk -- if a second run overwrites the diagnosis before verification completes, the workflow produces inconsistent results.
- Safe modification: Consider timestamped report directories (e.g., `.ui-audit/2026-03-26T12-00/`) or append a run counter.
- Test coverage: None.

## Missing Critical Features

**No automated tests:**
- Problem: The project has zero tests. No unit tests for the installer scripts. No integration tests for the SKILL.md dependency check logic. No end-to-end workflow validation.
- Blocks: Confident refactoring, CI/CD, contribution from others.

**No versioning or changelog:**
- Problem: There is no version number in SKILL.md, package.json (none exists), or any other file. No CHANGELOG.md. Users and the skill itself have no way to detect which version is installed.
- Blocks: Users cannot tell if they need to update. Installer cannot detect if the installed version is older or newer than the source.

**No uninstall mechanism:**
- Problem: Three installers exist (`install.sh`, `install.ps1`, `install.mjs`) but there is no uninstaller. If a user wants to remove the skill, they must manually delete `~/.claude/skills/ui-audit/` and manually remove the `extraKnownMarketplaces` entry from `~/.claude/settings.json`.
- Blocks: Clean removal, especially the settings.json modification which persists after skill deletion.

**No pipe-install support for install.sh:**
- Problem: `install.sh` header says `Usage: curl -fsSL <raw-url>/install.sh | bash` but the script requires `BASH_SOURCE[0]` to find the source directory, which is empty when piped. The script falls through to `SCRIPT_DIR=""` and then fails at the SKILL.md existence check. The advertised pipe-install does not work.
- Files: `install.sh` (lines 30-35, 38-46)
- Blocks: The most common installation pattern for CLI tools (curl-pipe-bash) silently fails.

## Test Coverage Gaps

**Everything is untested:**
- What's not tested: Dependency check Node.js logic, marketplace registration logic, installer scripts (all three platforms), SKILL.md workflow phases, report generation, framework detection.
- Files: All files in the project.
- Risk: Any change to SKILL.md could break the workflow silently. Installer bugs on Windows or Linux would go undetected. The inline Node.js could have edge cases (missing settings.json, malformed JSON, missing permissions) that are never exercised.
- Priority: High. The settings.json modification code is the highest priority for testing given its security implications.

## Dependencies at Risk

**ui-ux-pro-max plugin (nextlevelbuilder/ui-ux-pro-max-skill):**
- Risk: Third-party GitHub repo with no established track record visible from this codebase. No version pinning. The skill assumes a specific Python search script exists at a relative path (`skills/ui-ux-pro-max/scripts/search.py`). If the plugin restructures, the search command in SKILL.md line 160 breaks.
- Impact: Phase 1 (DIAGNOSE) and Phase 3 (VERIFY) depend entirely on this plugin.
- Migration plan: The 99-rule checklist is described inline in SKILL.md (lines 143-157), so basic auditing could continue without the plugin's search.py. But the design system generation and data-driven recommendations would be lost.

**frontend-design plugin (claude-plugins-official):**
- Risk: Listed as being from `claude-plugins-official` but this marketplace name suggests it is from Anthropic. If Anthropic reorganizes official plugins or renames the marketplace, the identifier breaks.
- Impact: Phase 2 (REDESIGN) depends entirely on this plugin.
- Migration plan: Phase 2 instructions in SKILL.md are detailed enough that Claude could perform a basic redesign without the plugin, but the "bold aesthetic direction" quality would degrade.

---

*Concerns audit: 2026-03-26*
