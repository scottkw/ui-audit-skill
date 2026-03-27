---
phase: 09-fix-goreleaser-archive-naming
plan: 01
subsystem: distribution
tags: [goreleaser, npm, archive-naming]

requires:
  - phase: 06-distribution
    provides: GoReleaser config and distribution test infrastructure
provides:
  - project_name override ensuring archives named ui-audit_* instead of ui-audit-skill_*
  - regression test TestGoReleaserProjectName guarding the project_name key
affects: [release-pipeline, npm-publish]

tech-stack:
  added: []
  patterns: [TDD RED-GREEN for config assertions]

key-files:
  created: []
  modified:
    - .goreleaser.yaml
    - internal/distribution/goreleaser_test.go

key-decisions:
  - "project_name: ui-audit placed as line 2 (immediately after version: 2) per GoReleaser convention"

patterns-established:
  - "Config assertion tests: read YAML, assertContains/assertNotContains for required keys"

requirements-completed: [NPM-04]

duration: 2min
completed: 2026-03-27
---

# Phase 9: Fix GoReleaser Archive Naming Summary

**Added `project_name: ui-audit` to .goreleaser.yaml with regression test so archive filenames match release.yml download patterns**

## Performance

- **Duration:** ~2 min
- **Started:** 2026-03-27
- **Completed:** 2026-03-27
- **Tasks:** 2
- **Files modified:** 2

## Accomplishments
- TDD RED phase: TestGoReleaserProjectName fails confirming the real defect (missing project_name key)
- GREEN phase: Added `project_name: ui-audit` to .goreleaser.yaml, all 11 distribution tests pass
- Archive filenames will now be `ui-audit_Darwin_arm64.tar.gz` matching release.yml expectations

## Task Commits

Each task was committed atomically:

1. **Task 1+2: Add regression test and fix** - `9dbfa4f` (fix: goreleaser project_name override + test)

## Files Created/Modified
- `.goreleaser.yaml` - Added `project_name: ui-audit` on line 2
- `internal/distribution/goreleaser_test.go` - Added TestGoReleaserProjectName asserting project_name key

## Decisions Made
None - followed plan as specified

## Deviations from Plan

None - plan executed exactly as written

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- GoReleaser archive naming fixed — npm-publish job will find correct filenames on next release
- All distribution tests pass (11/11)

---
*Phase: 09-fix-goreleaser-archive-naming*
*Completed: 2026-03-27*
