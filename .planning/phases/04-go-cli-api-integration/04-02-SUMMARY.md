---
phase: 04-go-cli-api-integration
plan: 02
subsystem: cmd
tags: [go, cobra, anthropic-sdk-go, streaming, integration-tests, report-parity]

# Dependency graph
requires:
  - phase: 04-go-cli-api-integration
    plan: 01
    provides: internal/claude package (NewClient, Stream, DiagnosePrompt, RedesignPrompt, VerifyPrompt, SummaryPrompt)
  - phase: 02-report-schema
    provides: report schema constants (DiagnosisSectionOrder, RedesignSectionOrder, VerificationSectionOrder, SummarySectionOrder)
  - phase: 03-go-cli-foundation
    provides: config.ResolveAPIKey, detect.Detect, Cobra command tree
provides:
  - Working diagnose, redesign, verify, run commands wired to claude.Stream
  - ANTHROPIC_BASE_URL env var injection for test/proxy isolation in all commands
  - Integration test suite with fake HTTP server validating all report schema headings
affects: [cmd/main.go, cross-platform binary distribution]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "ANTHROPIC_BASE_URL env var check before claude.NewClient -- enables test isolation and future proxy support without mock interfaces"
    - "anthropic.TextBlockParam{Text: ..., Type: 'text'} for System field (not anthropic.NewTextBlock which returns ContentBlockParamUnion)"
    - "t.Chdir(tmpDir) + t.Setenv for hermetic test isolation -- no global state leaks between tests"
    - "Rotating fake server in TestRunChaining -- returns phase-specific canned SSE per request index"

key-files:
  created:
    - "internal/cmd/audit_test.go -- six integration tests: TestDiagnoseWritesReport, TestRedesignWritesReport, TestVerifyWritesReport, TestReportSchemaParity (table-driven), TestRunChaining, TestDiagnoseStreamError"
  modified:
    - "internal/cmd/diagnose.go -- replaced stub with working runDiagnose: detect, stream, write report; ANTHROPIC_BASE_URL support"
    - "internal/cmd/redesign.go -- replaced stub with runRedesign: reads diagnosis, streams, writes redesign report"
    - "internal/cmd/verify.go -- replaced stub with runVerify: reads diagnosis+redesign, streams, writes verification report"
    - "internal/cmd/run.go -- replaced stub with runFull chaining all three phases plus writeSummary"

key-decisions:
  - "TextBlockParam{Text, Type} literal instead of NewTextBlock() -- NewTextBlock returns ContentBlockParamUnion, System field requires []TextBlockParam"
  - "ANTHROPIC_BASE_URL injection in all four commands -- not test-only code; enables proxy/VPN configurations at runtime"
  - "fakeCmd().SetContext(context.Background()) -- cobra.Command requires non-nil context for cmd.Context() used by claude.Stream"
  - "Rotating request counter in TestRunChaining -- single server handles four sequential calls with phase-appropriate canned responses"

# Metrics
duration: 165s
completed: 2026-03-26
---

# Phase 4 Plan 02: Go CLI API Integration -- Command Wiring and Integration Tests Summary

**Four Cobra commands wired to claude.Stream with disk-backed report write, ANTHROPIC_BASE_URL injection, and six passing integration tests validating full schema parity via httptest.Server**

## Performance

- **Duration:** 165s (~2m 45s)
- **Started:** 2026-03-26T18:27:08Z
- **Completed:** 2026-03-26T18:29:53Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments

- Replaced all four stub commands (diagnose, redesign, verify, run) with working implementations that call `claude.Stream` and write structured reports to `.ui-audit/`
- `runRedesign` reads the prior diagnosis report and embeds it in the prompt; `runVerify` reads both prior reports
- `runFull` chains all three phases sequentially then calls `writeSummary` which reads all three reports and generates the summary
- Added `ANTHROPIC_BASE_URL` env var check to all four command implementations — enables httptest.Server injection for testing and proxy support at runtime
- Six integration tests pass: per-command report write validation, table-driven schema parity test (RPT-03), full chaining test, and error path test (no file written on stream error)

## Task Commits

Each task was committed atomically:

1. **Task 1: Wire diagnose, redesign, verify, run commands** - `5e51e8a` (feat)
2. **Task 2: Integration tests with fake HTTP server** - `541de02` (test)

## Files Created/Modified

- `internal/cmd/diagnose.go` - `runDiagnose`: resolve API key, detect framework, ANTHROPIC_BASE_URL opt, stream to stdout, write `.ui-audit/ui-audit-diagnosis.md`
- `internal/cmd/redesign.go` - `runRedesign`: reads diagnosis report, builds RedesignPrompt, streams, writes `.ui-audit/ui-audit-redesign.md`
- `internal/cmd/verify.go` - `runVerify`: reads diagnosis+redesign reports, builds VerifyPrompt, streams, writes `.ui-audit/ui-audit-verification.md`
- `internal/cmd/run.go` - `runFull` chains runDiagnose -> runRedesign -> runVerify -> writeSummary; `writeSummary` reads all three reports and writes `.ui-audit/ui-audit-summary.md`
- `internal/cmd/audit_test.go` - six integration tests using httptest.Server + ANTHROPIC_BASE_URL injection

## Decisions Made

- `anthropic.TextBlockParam{Text: ..., Type: "text"}` literal used for the `System` field — `anthropic.NewTextBlock()` returns `ContentBlockParamUnion` which is incompatible with `[]anthropic.TextBlockParam`
- `ANTHROPIC_BASE_URL` pattern added to all commands (not test-only) — future proxy/VPN/staging support without code changes
- `fakeCmd().SetContext(context.Background())` required — `cmd.Context()` panics or returns nil context on a zero-value `*cobra.Command`

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] TextBlockParam type mismatch for System field**
- **Found during:** Task 1 verification (`go build`)
- **Issue:** Plan specified `[]anthropic.TextBlockParam{anthropic.NewTextBlock(claude.SystemPrompt)}` but `NewTextBlock` returns `ContentBlockParamUnion`, not `TextBlockParam`
- **Fix:** Used `anthropic.TextBlockParam{Text: claude.SystemPrompt, Type: "text"}` struct literal directly
- **Files modified:** `internal/cmd/diagnose.go`, `internal/cmd/redesign.go`, `internal/cmd/verify.go`, `internal/cmd/run.go`
- **Commit:** `5e51e8a`

**2. [Rule 1 - Bug] nil context in fakeCmd**
- **Found during:** Task 2 TDD RED phase (tests failed with "nil Context")
- **Issue:** `&cobra.Command{}` zero value has nil context; `cmd.Context()` returns nil which the HTTP client rejects
- **Fix:** Added `cmd.SetContext(context.Background())` in `fakeCmd()` test helper
- **Files modified:** `internal/cmd/audit_test.go`
- **Commit:** `541de02`

## Known Stubs

None — all four commands are fully wired. No placeholder text or hardcoded empty values in the report output path.

## Self-Check: PASSED

- internal/cmd/diagnose.go: FOUND
- internal/cmd/redesign.go: FOUND
- internal/cmd/verify.go: FOUND
- internal/cmd/run.go: FOUND
- internal/cmd/audit_test.go: FOUND
- Commit 5e51e8a (feat: wire commands): FOUND
- Commit 541de02 (test: integration tests): FOUND
- go build ./...: PASSED
- go vet ./...: PASSED
- go test ./internal/... -count=1: ALL PASS (6 cmd tests + all prior tests)
