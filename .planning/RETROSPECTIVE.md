# Project Retrospective

*A living document updated after each milestone. Lessons feed forward into future planning.*

## Milestone: v1.0 — MVP

**Shipped:** 2026-03-27
**Phases:** 9 | **Plans:** 14 | **Timeline:** 2 days (2026-03-26 → 2026-03-27)

### What Was Built
- Claude Code marketplace plugin with SHA-pinned source distribution
- Go CLI with streaming Claude API integration, Cobra command tree, and 7+ framework auto-detection
- Report schema formalized as Go constants with golden fixture parity tests
- Platform rule files for Cursor, Windsurf, Codex, and Continue.dev
- Cross-platform distribution via GoReleaser, Homebrew tap, and npm platform binary sub-packages
- End-to-end release pipeline: git tag push triggers builds, npm publishes, and Homebrew tap update

### What Worked
- **Inside-out phase ordering:** Building from plugin packaging → schema → CLI foundation → API → platforms → distribution meant each phase had stable foundations to build on
- **Schema-first approach:** Locking report format as Go constants before CLI implementation prevented drift between skill and CLI output
- **TDD for identity consolidation:** RED/GREEN approach in Phase 7 caught the real identity mismatch defect
- **Gap closure phases (7-9):** Milestone audit surfaced real integration issues; dedicated phases fixed them cleanly rather than patching ad-hoc
- **Rapid execution:** 9 phases with 14 plans completed in 2 days

### What Was Inefficient
- **Identity mismatch discovered late:** GitHub owner inconsistency (kencrema vs scottkw) required a dedicated Phase 7 that could have been caught earlier with a cross-file identity check
- **GoReleaser archive naming mismatch:** Phase 9 was needed because Phase 6 and Phase 8 didn't validate that GoReleaser output filenames matched release.yml download patterns end-to-end
- **SUMMARY one-liner extraction:** Frontmatter `one_liner` fields weren't consistently populated across all phases, making automated milestone summaries incomplete

### Patterns Established
- **Report schema as Go constants:** All delivery mechanisms (skill, CLI, rule files) reference the same heading/table structure
- **Platform rule files from stable workflow:** Write rule files after the core workflow stabilizes, not before
- **npm scoped packages with platform sub-packages:** `@scottkw/ui-audit` with per-platform binary packages (`-darwin-arm64`, `-darwin-x64`, `-linux-x64`, `-win32-x64`)
- **marketplace.json SHA pinning:** Source-pinned distribution with manual SHA update on each release

### Key Lessons
- **Validate cross-file identity early:** When multiple config files reference the same owner/org, add a regression test in the first phase
- **Test CI pipeline patterns end-to-end:** Download patterns in CI must be validated against actual build output filenames, not assumed to match
- **Populate SUMMARY frontmatter consistently:** One-liners and tags should be filled for every plan to enable automated milestone reporting

### Cost Observations
- Model mix: Primarily Opus for execution, Sonnet for research/planning agents
- Sessions: ~5-6 sessions across 2 days
- Notable: High velocity — 14 plans in 2 days with full verification on each phase

---

## Cross-Milestone Trends

| Metric | v1.0 |
|--------|------|
| Phases | 9 |
| Plans | 14 |
| Timeline | 2 days |
| Gap closure phases | 3 (Phases 7-9) |
| Requirements satisfied | 23/23 |
| Tech debt items | 5 (all non-critical) |
