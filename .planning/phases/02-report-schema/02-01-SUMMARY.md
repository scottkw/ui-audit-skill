---
phase: 02-report-schema
plan: 01
subsystem: report-schema
tags: [go, constants, fixtures, schema, tdd]
dependency_graph:
  requires: []
  provides: [internal/report/schema.go, testdata/diagnosis.md, testdata/redesign.md, testdata/verification.md, testdata/summary.md]
  affects: [phase-03-go-cli, phase-04-integration]
tech_stack:
  added: [go-module]
  patterns: [golden-fixture-testing, go-constants-schema, tdd-red-green]
key_files:
  created:
    - go.mod
    - testdata/diagnosis.md
    - testdata/redesign.md
    - testdata/verification.md
    - testdata/summary.md
    - internal/report/schema.go
    - internal/report/schema_test.go
  modified: []
decisions:
  - "Module path github.com/kenstott/ui-audit-skill matches repo name to avoid external resolution failures"
  - "Constants derived verbatim from SKILL.md templates to guarantee parity"
  - "Relative path ../../testdata/ used in tests (not go:embed) for simplicity; upgrade to embed in Phase 4 if needed"
metrics:
  duration: "~2 minutes"
  completed: "2026-03-26"
  tasks: 2
  files_created: 7
---

# Phase 02 Plan 01: Report Schema — Summary

## One-liner

Go module bootstrapped with `internal/report/schema.go` constants and four `testdata/*.md` golden fixtures extracted verbatim from SKILL.md templates, with 10 parity tests proving zero drift.

## What Was Built

### Task 1: Bootstrap Go module and golden fixture files

Initialized the Go module `github.com/kenstott/ui-audit-skill` and created four golden fixture files in `testdata/`. Each fixture was extracted verbatim from the embedded markdown templates in `skills/ui-audit/SKILL.md`, covering the complete heading structure, table column schemas, and section ordering for all four report types. The diagnosis fixture includes all 10 priority subsections (P1–P10) with severity labels.

**Artifacts:**
- `go.mod` — module declaration with `module github.com/kenstott/ui-audit-skill`
- `testdata/diagnosis.md` — 10 P-sections with findings table headers
- `testdata/redesign.md` — Aesthetic Direction, Issues Addressed, Files Changed, Design Decisions
- `testdata/verification.md` — Before/After Comparison, Score, Regressions, New Issues, Verdict
- `testdata/summary.md` — Overview, Aesthetic Direction, Key Changes, Files Changed, Remaining Work, Reports

### Task 2: Schema constants and parity tests (TDD)

**RED:** Wrote `internal/report/schema_test.go` with 10 tests. All failed immediately (no schema.go).

**GREEN:** Created `internal/report/schema.go` (package `report`) with all heading, column, and section-order constants. All 10 tests pass. `go test ./...` exits 0.

**Constants defined:**
- Diagnosis: 5 heading constants, 10 P1–P10 priority constants, `DiagnosisFindingColumns`, `DiagnosisSectionOrder`
- Redesign: 5 heading constants, `RedesignIssueColumns`, `RedesignFilesColumns`, `RedesignSectionOrder`
- Verification: 6 heading constants, `VerificationComparisonColumns`, `VerificationSectionOrder`
- Summary: 7 heading constants, `SummarySectionOrder`

## Tests Passing

```
=== RUN   TestDiagnosisFixtureContainsAllHeadings --- PASS
=== RUN   TestDiagnosisFixtureContainsAllPriorities --- PASS
=== RUN   TestDiagnosisColumnHeaders --- PASS
=== RUN   TestRedesignFixtureContainsAllHeadings --- PASS
=== RUN   TestRedesignColumnHeaders --- PASS
=== RUN   TestVerificationFixtureContainsAllHeadings --- PASS
=== RUN   TestVerificationColumnHeaders --- PASS
=== RUN   TestSummaryFixtureContainsAllHeadings --- PASS
=== RUN   TestSectionOrder (4 subtests) --- PASS
=== RUN   TestFixtureCount --- PASS
ok  github.com/kenstott/ui-audit-skill/internal/report  0.198s
```

## Commits

| Hash | Message |
|------|---------|
| ef9a0e1 | feat(02-01): bootstrap Go module and create golden fixture files |
| 579cc3b | test(02-01): add failing parity tests for report schema constants |
| 210ecba | feat(02-01): implement report schema constants in internal/report/schema.go |

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None. All fixture files use placeholder tokens (`<timestamp>`, `<project-name>`, etc.) that are intentional — they document runtime-variable fields, not absent functionality.

## Requirements Satisfied

- RPT-01: Report format spec exists as Go constants + golden fixture files covering all four report types. Machine-verifiable parity between skill templates and constants is enforced by 10 passing tests.

## Self-Check: PASSED

Files verified:
- go.mod: FOUND
- testdata/diagnosis.md: FOUND
- testdata/redesign.md: FOUND
- testdata/verification.md: FOUND
- testdata/summary.md: FOUND
- internal/report/schema.go: FOUND
- internal/report/schema_test.go: FOUND

Commits verified:
- ef9a0e1: FOUND
- 579cc3b: FOUND
- 210ecba: FOUND
