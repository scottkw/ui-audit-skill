---
phase: 04-go-cli-api-integration
plan: 01
subsystem: api
tags: [go, anthropic-sdk-go, streaming, sse, claude, internal-package]

# Dependency graph
requires:
  - phase: 02-report-schema
    provides: report schema constants (DiagnosisSectionOrder, RedesignSectionOrder, VerificationSectionOrder, SummarySectionOrder, priority subsections, column names)
  - phase: 03-go-cli-foundation
    provides: Go module with Cobra CLI, config package with ResolveAPIKey
provides:
  - internal/claude package with NewClient, Stream, DiagnosePrompt, RedesignPrompt, VerifyPrompt, SummaryPrompt
  - anthropic-sdk-go v1.27.1 in go.mod
  - SSE streaming loop with dual error check pattern (pre-stream 4xx + mid-stream error events)
  - httptest.Server-based integration tests for streaming behavior (no live API key required)
affects: [04-go-cli-api-integration plan-02, cmd/diagnose, cmd/redesign, cmd/verify, cmd/run]

# Tech tracking
tech-stack:
  added:
    - "github.com/anthropics/anthropic-sdk-go v1.27.1 (Anthropic Go SDK, streaming via ssestream)"
    - "github.com/tidwall/gjson v1.18.0 (transitive, JSON parsing for SSE)"
    - "github.com/tidwall/sjson v1.2.5 (transitive)"
    - "golang.org/x/sync v0.16.0 (transitive)"
  patterns:
    - "Single-assignment NewStreaming pattern: stream := client.Messages.NewStreaming(ctx, params) -- no error return"
    - "Dual error check: pre-stream errors surface via stream.Err() on first Next()=false; mid-stream SSE error events also via stream.Err()"
    - "Real-time + accumulation: fmt.Fprint(w, d.Text) for streaming + strings.Builder for full response"
    - "Prompt anchoring: all prompt builders use report.* constants to embed section headings -- no magic strings"
    - "httptest.Server injection via option.WithBaseURL for integration testing without live API key"

key-files:
  created:
    - "internal/claude/client.go -- NewClient constructor wrapping anthropic.NewClient with option.WithAPIKey"
    - "internal/claude/stream.go -- Stream function with SSE streaming loop and dual error check"
    - "internal/claude/prompt.go -- DiagnosePrompt, RedesignPrompt, VerifyPrompt, SummaryPrompt builders"
    - "internal/claude/stream_test.go -- 3 integration tests: happy path, mid-stream error, bad API key"
  modified:
    - "go.mod -- added anthropic-sdk-go v1.27.1 and transitive dependencies"
    - "go.sum -- updated with new dependency checksums"

key-decisions:
  - "DefaultModel = ModelClaudeSonnet4_5_20250929 (pinned constant, not magic string, overrideable later)"
  - "DefaultMaxTokens = 8192 (sufficient for audit reports; streaming avoids HTTP timeout concerns)"
  - "SystemPrompt established as package-level const for consistent persona across all phases"
  - "===== as separator in embedded report content (avoids --- conflicts with markdown frontmatter parsing)"
  - "option.WithBaseURL injection pattern for test isolation -- no mock interface needed"

patterns-established:
  - "Stream function is the single source of truth for all Anthropic API calls in the CLI"
  - "All prompt builders reference report.* constants -- guaranteed schema parity with SKILL.md"
  - "httptest.Server for SSE integration testing: serves canned event: / data: / blank-line sequences"

requirements-completed: [CLI-05]

# Metrics
duration: 2min
completed: 2026-03-26
---

# Phase 4 Plan 01: Go CLI API Integration -- internal/claude Package Summary

**anthropic-sdk-go v1.27.1 streaming client with SSE dual-error-check loop and schema-anchored prompt builders for all four audit phases**

## Performance

- **Duration:** 2 min
- **Started:** 2026-03-26T18:22:26Z
- **Completed:** 2026-03-26T18:24:30Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments

- Created `internal/claude` package with NewClient, Stream, and four prompt builder functions
- Stream uses single-assignment NewStreaming pattern with dual error check (pre-stream 4xx and mid-stream SSE error events)
- All prompt builders use `report.*SectionOrder` constants as heading anchors -- no magic strings, guaranteed schema parity
- Three passing integration tests cover the full error surface using httptest.Server with canned SSE -- no live API key required

## Task Commits

Each task was committed atomically:

1. **Task 1: Add SDK dependency and create internal/claude package** - `696ebb1` (feat)
2. **Task 2: Stream integration tests using httptest.Server** - `09d6490` (test)

## Files Created/Modified

- `internal/claude/client.go` - NewClient constructor: prepends option.WithAPIKey to opts, returns *anthropic.Client
- `internal/claude/stream.go` - Stream function: single-assignment NewStreaming, loop with TextDelta extraction, dual stream.Err() check
- `internal/claude/prompt.go` - DiagnosePrompt, RedesignPrompt, VerifyPrompt, SummaryPrompt using report.* constants
- `internal/claude/stream_test.go` - TestStream (happy path), TestStreamMidStreamError, TestStreamBadAPIKey via httptest.Server
- `go.mod` - Added anthropic-sdk-go v1.27.1 + transitive deps (gjson, sjson, tidwall/match, tidwall/pretty, golang.org/x/sync)
- `go.sum` - Updated checksums

## Decisions Made

- DefaultModel pinned to `ModelClaudeSonnet4_5_20250929` (SDK constant, compile-time safe, easy to change later)
- `=====` used as separator between embedded report content in prompts (avoids `---` markdown frontmatter conflicts)
- `option.WithBaseURL` injection for test isolation -- avoids needing a mock interface; tests the full real streaming path

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None - the SDK's single-return `NewStreaming()` pattern and `stream.Err()` dual-check worked as documented in the research file.

## User Setup Required

None - no external service configuration required for this plan. Tests use httptest.Server; live API calls require ANTHROPIC_API_KEY at runtime (handled by config package from Phase 03).

## Next Phase Readiness

- `internal/claude` package is complete and tested; plan 02 can wire `cmd/diagnose`, `cmd/redesign`, `cmd/verify`, and `cmd/run` to call `claude.Stream` with prompts from `claude.DiagnosePrompt`, etc.
- All four prompt builders produce schema-anchored prompts ready to use immediately
- The streaming loop handles all error cases; command files only need to call `claude.Stream` and write the result to `.ui-audit/`

---
*Phase: 04-go-cli-api-integration*
*Completed: 2026-03-26*

## Self-Check: PASSED

- internal/claude/client.go: FOUND
- internal/claude/stream.go: FOUND
- internal/claude/prompt.go: FOUND
- internal/claude/stream_test.go: FOUND
- 04-01-SUMMARY.md: FOUND
- Commit 696ebb1 (feat: internal/claude package): FOUND
- Commit 09d6490 (test: stream integration tests): FOUND
- All 3 tests pass: TestStream, TestStreamMidStreamError, TestStreamBadAPIKey
- go build ./internal/claude/...: PASSED
- go test ./internal/...: ALL PASS (claude, config, detect, report)
