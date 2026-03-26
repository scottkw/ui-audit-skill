# Phase 4: Go CLI API Integration — Research

**Researched:** 2026-03-26
**Domain:** Go streaming API integration with anthropic-sdk-go, SSE error handling, file I/O for markdown reports, integration testing
**Confidence:** HIGH

---

## Summary

Phase 4 wires the four stub commands (`run`, `diagnose`, `redesign`, `verify`) to the Anthropic API via `anthropic-sdk-go`. Each command sends a crafted prompt to Claude, streams the response to stdout in real time, accumulates the full text, then writes the appropriate `.ui-audit/` report file using the schema constants from `internal/report`. The `run` command chains all three phases sequentially.

The highest-risk item identified in STATE.md — mid-stream SSE error behavior — has been verified. The Go SDK's `ssestream.Stream[T]` handles `type: error` SSE events by setting `stream.Err()` and returning `false` from `stream.Next()`. Because the HTTP response status is already 200 by the time the error event arrives, the error surfaces through `stream.Err()` (not through the initial `NewStreaming()` call). The correct pattern is: check `err` from `NewStreaming` first (catches pre-stream 4xx/5xx), then check `stream.Err()` after the loop exits (catches mid-stream error events). Both must be non-nil for the CLI to exit non-zero.

RPT-02 (schema parity) is satisfied by having every command write report files using the constants from `internal/report` as structural anchors. RPT-03 (integration test) requires a new integration test that calls a command's `Run` function against a temp directory and asserts the output file contains the required headings — no live API call needed because prompts are parameterized and the test uses a fake/stub client.

**Primary recommendation:** Add `anthropic-sdk-go v1.27.1` to `go.mod`, implement a shared `internal/claude` package that owns client construction and streaming loop logic, then have each command delegate to it. Keep the streaming loop in one place — not replicated across four command files.

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| CLI-05 | Streaming API calls to Claude via `anthropic-sdk-go` with correct mid-stream error handling | `client.Messages.NewStreaming()` returns `*ssestream.Stream[MessageStreamEventUnion]`; loop with `stream.Next()` + `stream.Current()`; check `stream.Err()` after loop; mid-stream SSE error events set `stream.Err()` and return false; both the initial call error and `stream.Err()` must be checked for complete coverage |
| RPT-02 | Go CLI produces `.ui-audit/` reports identical in structure to SKILL.md output | Use `internal/report` constants as headings when writing reports; prompts instruct Claude to follow the exact schema; CLI writes to `.ui-audit/ui-audit-{phase}.md` |
| RPT-03 | Integration tests validate report schema parity between skill template and CLI output | Test table-drives each command; asserts output file contains all required heading constants from `internal/report`; existing `testdata/*.md` fixtures serve as schema reference |
</phase_requirements>

---

## Project Constraints (from CLAUDE.md)

- Go CLI uses `go fmt`, `golangci-lint`, context-aware functions (`ctx context.Context`)
- Module path `github.com/kenstott/ui-audit-skill` — locked in Phase 2
- No global installs; dependencies via `go get` into the module
- GSD workflow enforcement: use `/gsd:execute-phase` for all planned work
- Binary is `ui-audit`; report files go to `.ui-audit/` in the CWD where the CLI is invoked

---

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/anthropics/anthropic-sdk-go` | v1.27.1 | Streaming Claude API calls, model constants, error types | Official Anthropic Go SDK; provides `NewStreaming()`, `Message.Accumulate()`, `ssestream.Stream[T]`; verified via proxy.golang.org 2026-03-26 |
| Go stdlib (`os`, `fmt`, `strings`, `path/filepath`, `time`) | 1.26.1 | Report file I/O, directory creation, timestamp formatting | No external dependency needed for file writes |
| Already-present: `github.com/spf13/cobra` | v1.10.2 | Command routing already wired | Phase 3 already added; no version bump needed |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/anthropics/anthropic-sdk-go/option` | (same module) | `option.WithAPIKey()` for client construction | Required at `anthropic.NewClient()` call site |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `anthropic-sdk-go` | Raw `net/http` SSE client | SDK handles SSE parsing, reconnect, event dispatch, model constants. Hand-rolling is weeks of work for no benefit. |
| `message.Accumulate(event)` | Manual string builder | `Accumulate` builds the canonical `anthropic.Message` struct; manual build misses stop-reason, usage, and model fields that may be needed later |

**Installation:**

```bash
cd /Users/ken/dev/ui-audit-skill
go get github.com/anthropics/anthropic-sdk-go@v1.27.1
```

This adds the SDK and its transitive dependencies (`github.com/tidwall/gjson`, `github.com/tidwall/sjson`) to `go.mod`.

---

## Architecture Patterns

### Recommended Project Structure

```
internal/
├── claude/          # NEW: shared Claude API client and streaming loop
│   ├── client.go    # NewClient(apiKey string) *anthropic.Client
│   └── stream.go    # Stream(ctx, client, params, w io.Writer) (string, error)
├── cmd/
│   ├── run.go       # chains diagnose->redesign->verify
│   ├── diagnose.go  # builds DiagnoseParams, calls claude.Stream, writes report
│   ├── redesign.go  # reads diagnosis.md, builds RedesignParams, writes report
│   ├── verify.go    # reads diagnosis+redesign.md, builds VerifyParams, writes report
│   └── ...
├── report/          # already exists: schema constants
└── detect/          # already exists: framework detection
```

### Pattern 1: Streaming Loop with Dual Error Check

**What:** `NewStreaming()` can fail immediately (bad API key, network error) or mid-stream (overload, rate limit). Both paths must produce a non-zero exit.

**When to use:** Every command that calls the Anthropic API.

**Example:**

```go
// Source: https://platform.claude.com/docs/en/api/messages-streaming (verified 2026-03-26)
// and anthropic-sdk-go examples/message-streaming/main.go (verified 2026-03-26)
func Stream(ctx context.Context, client *anthropic.Client, params anthropic.MessageNewParams, w io.Writer) (string, error) {
    stream := client.Messages.NewStreaming(ctx, params)

    var sb strings.Builder
    for stream.Next() {
        event := stream.Current()
        switch ev := event.AsAny().(type) {
        case anthropic.ContentBlockDeltaEvent:
            switch d := ev.Delta.AsAny().(type) {
            case anthropic.TextDelta:
                fmt.Fprint(w, d.Text)
                sb.WriteString(d.Text)
            }
        }
    }
    fmt.Fprintln(w) // trailing newline after stream ends

    if err := stream.Err(); err != nil {
        return "", fmt.Errorf("stream error: %w", err)
    }
    return sb.String(), nil
}
```

Key points:
- `NewStreaming()` does NOT return an error; it returns `*ssestream.Stream[MessageStreamEventUnion]` directly. The initial HTTP error (bad key, 4xx) will appear as `stream.Err()` on the first `stream.Next()` call returning false.
- Mid-stream SSE `event: error` events (e.g., overloaded_error) are caught by the SDK's `ssestream` decoder, which sets `stream.Err()` and returns `false` from `Next()`. The status code in this case is 200 (HTTP response already sent), but the SDK correctly surfaces it as an error.
- Always call `stream.Err()` after the loop — never assume a false from `Next()` means clean EOF.

### Pattern 2: Report Writer

**What:** Each command streams Claude's response, then writes the result to `.ui-audit/<filename>`.

**When to use:** `diagnose`, `redesign`, `verify`, and the final summary write in `run`.

**Example:**

```go
// Source: internal/report/schema.go (existing Phase 2 constants)
func writeReport(dir, filename, content string) error {
    if err := os.MkdirAll(dir, 0755); err != nil {
        return fmt.Errorf("creating report dir: %w", err)
    }
    path := filepath.Join(dir, filename)
    if err := os.WriteFile(path, []byte(content), 0644); err != nil {
        return fmt.Errorf("writing report %s: %w", filename, err)
    }
    return nil
}
```

Report filenames (from SKILL.md):
- `ui-audit-diagnosis.md`
- `ui-audit-redesign.md`
- `ui-audit-verification.md`
- `ui-audit-summary.md`

### Pattern 3: Prompt Construction

**What:** Each phase needs a structured prompt that tells Claude to produce output matching the report schema exactly.

**When to use:** One prompt-builder function per phase.

The prompt for each phase must:
1. State the task (diagnose / redesign / verify)
2. Include the detected framework (from `detect.Detect(cwd)`)
3. Embed the exact section headings from `internal/report` constants so Claude structures its output accordingly
4. For redesign and verify: instruct Claude to read prior reports (or pass their content as context)
5. Specify the model (use `anthropic.ModelClaudeSonnet4_5_20250929` or current latest — see model constants in SDK)

**System prompt approach:** Use `anthropic.NewUserMessage` with the full audit instructions. A separate system message can establish the "you are a UI auditor" persona.

### Pattern 4: Sequential Phase Chaining in `run`

**What:** `ui-audit run` must execute diagnose → redesign → verify in order, stopping on first error.

```go
// run.go RunE body
func runFull(cmd *cobra.Command, args []string) error {
    if err := runDiagnose(cmd, args); err != nil {
        return err
    }
    if err := runRedesign(cmd, args); err != nil {
        return err
    }
    return runVerify(cmd, args)
}
```

Factor each phase into a named function (`runDiagnose`, `runRedesign`, `runVerify`) so both the individual commands and `run` can call them.

### Anti-Patterns to Avoid

- **Swallowing stream.Err():** Checking only the error from `NewStreaming()` and ignoring `stream.Err()` after the loop will miss all mid-stream failures. The CLI will appear to succeed and write an empty or truncated report.
- **Hardcoding headings in prompts:** Duplicating heading strings in both prompts and in `internal/report` constants introduces drift. Reference constants or derive the prompt string from them.
- **Writing reports before stream completes:** Accumulate the full response string first, then write to disk. Partial writes on mid-stream failure leave corrupted reports.
- **Ignoring CWD for report directory:** The report directory (`.ui-audit/`) must be relative to the directory the user invoked the CLI from, not the binary location. Use `os.Getwd()`.
- **Re-reading prior reports as file paths vs content:** For redesign and verify, pass the content of prior reports as part of the prompt context. Don't rely on Claude reading from disk paths — the CLI invokes a new stateless API call each time.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| SSE parsing | Custom `bufio.Scanner` SSE decoder | `anthropic-sdk-go` `ssestream` package | Handles field splitting, data accumulation, empty-line dispatch, keep-alives, error events — edge cases multiply fast |
| API error types | Custom error structs | `shared.OverloadedError`, `shared.RateLimitError` from SDK | SDK provides typed errors with proper HTTP status mapping |
| Message accumulation | Manual string concatenation for final message | `message.Accumulate(event)` | Correctly handles multi-block responses, usage tracking, stop reason |
| Model name strings | Magic string constants `"claude-3-5-sonnet-20241022"` | `anthropic.ModelClaudeSonnet4_5_20250929` (or current) | Compile-time constants in SDK; string typos are silent runtime failures |
| Retry logic | Custom backoff loop | Not needed in Phase 4; surface error and exit non-zero | Retry adds complexity; Phase 4 success criterion is correct error reporting, not automatic recovery |

**Key insight:** The SDK's `ssestream.Stream[T]` is the canonical Go SSE consumer for Anthropic. The error event case (`case "error":`) is handled inside the SDK — do not attempt to detect it by inspecting raw event data.

---

## Common Pitfalls

### Pitfall 1: NewStreaming() Does Not Return An Error

**What goes wrong:** Developer writes `stream, err := client.Messages.NewStreaming(...)` expecting an error return, gets a compile error, then restructures to ignore errors entirely.

**Why it happens:** Most Go library functions follow `(value, error)` convention. `NewStreaming` returns only `*ssestream.Stream[MessageStreamEventUnion]` — no error return.

**How to avoid:** Use `stream := client.Messages.NewStreaming(ctx, params)` (single assignment). The stream internally defers the HTTP response parsing; errors surface through `stream.Err()` after the first failed `stream.Next()`.

**Warning signs:** `too many return values` compile error on `NewStreaming` call.

### Pitfall 2: Mid-Stream Error Has HTTP Status 200

**What goes wrong:** Code checks `if httpErr, ok := err.(*anthropic.APIStatusError); ok { ... httpErr.StatusCode ... }` and expects 529 for overload — gets 200 instead. Logging/alerting misclassifies it as a success.

**Why it happens:** HTTP 200 was sent before the error event arrived. The SDK sets `stream.Err()` to a formatted string (`"received error while streaming: ..."`) from the raw SSE data, not an `*APIStatusError` with the semantic status code.

**How to avoid:** Treat any non-nil `stream.Err()` as a failure regardless of whether it looks like an HTTP error. For CLI purposes, wrap with `fmt.Errorf` and return — Cobra will exit non-zero.

**Warning signs:** Empty report files alongside zero exit code.

### Pitfall 3: CWD vs Binary Directory

**What goes wrong:** `.ui-audit/` is created relative to the binary's location (e.g., `/usr/local/bin/.ui-audit/`) instead of the user's project directory.

**Why it happens:** `filepath.Join(".", ".ui-audit")` works fine in tests (where CWD is the project root) but fails when the binary is installed globally.

**How to avoid:** Always resolve the report directory as `filepath.Join(cwd, ".ui-audit")` where `cwd, _ = os.Getwd()`.

**Warning signs:** Reports appear in unexpected directories; user can't find output.

### Pitfall 4: Prior Report Content vs Path in Prompts

**What goes wrong:** The redesign prompt says "read `.ui-audit/ui-audit-diagnosis.md`" as an instruction to Claude. Claude cannot read files from disk — the CLI must read the file and embed its content in the prompt.

**Why it happens:** SKILL.md instructs Claude (the agent, which can use tools) to re-read reports. The CLI's Claude API call has no file-reading tool — it's a pure text exchange.

**How to avoid:** In `redesign` and `verify` commands, `os.ReadFile` the prior report(s) and embed the content in the user message as a quoted block.

**Warning signs:** Redesign/verify report contains generic content unrelated to the actual diagnosis findings.

### Pitfall 5: Report Written Before Full Accumulation

**What goes wrong:** Report file is written inside the streaming loop after each token, leaving a truncated file if the stream errors mid-way.

**Why it happens:** "Write as we go" seems efficient.

**How to avoid:** Accumulate all streamed text into a `strings.Builder`, then write to disk only after `stream.Next()` returns false AND `stream.Err() == nil`.

**Warning signs:** Reports end mid-sentence; file exists with non-zero exit code.

---

## Code Examples

Verified patterns from official sources:

### Client Construction

```go
// Source: anthropic-sdk-go examples/message-streaming/main.go (v1.27.1)
client := anthropic.NewClient(
    option.WithAPIKey(apiKey), // apiKey from config.ResolveAPIKey()
)
```

### Streaming Loop (canonical)

```go
// Source: platform.claude.com/docs/en/api/messages-streaming (Go example, verified 2026-03-26)
stream := client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
    Model:     anthropic.ModelClaudeOpus4_6,
    MaxTokens: 8192,
    Messages: []anthropic.MessageParam{
        anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
    },
})

var sb strings.Builder
for stream.Next() {
    event := stream.Current()
    switch ev := event.AsAny().(type) {
    case anthropic.ContentBlockDeltaEvent:
        switch d := ev.Delta.AsAny().(type) {
        case anthropic.TextDelta:
            fmt.Print(d.Text)   // stream to terminal
            sb.WriteString(d.Text)
        }
    }
}
if err := stream.Err(); err != nil {
    return fmt.Errorf("stream error: %w", err)
}
result := sb.String()
```

### SSE Error Event (raw format, for understanding)

```
event: error
data: {"type": "error", "error": {"type": "overloaded_error", "message": "Overloaded"}}
```

Source: platform.claude.com/docs/en/api/messages-streaming — "Error events" section (verified 2026-03-26). The SDK converts this SSE event into `stream.Err() = fmt.Errorf("received error while streaming: %s", data)`.

### Report File Write

```go
// Pattern consistent with Phase 3 config.Save approach
reportDir := filepath.Join(cwd, ".ui-audit")
if err := os.MkdirAll(reportDir, 0755); err != nil {
    return fmt.Errorf("creating .ui-audit: %w", err)
}
path := filepath.Join(reportDir, "ui-audit-diagnosis.md")
if err := os.WriteFile(path, []byte(content), 0644); err != nil {
    return fmt.Errorf("writing diagnosis report: %w", err)
}
```

### Prompt with Schema Anchors

```go
// Use report constants to anchor the required headings
import "github.com/kenstott/ui-audit-skill/internal/report"

prompt := fmt.Sprintf(`You are a UI/UX auditor. Audit the %s project at %s.
Produce a diagnosis report with EXACTLY these section headings in this order:
%s
%s
%s
%s
%s
...`, framework, projectDir,
    report.DiagnosisTitle,
    report.DiagnosisSectionSummary,
    report.DiagnosisSectionDesignSystem,
    report.DiagnosisSectionFindings,
    report.DiagnosisSectionFilesScanned,
)
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `anthropic-sdk-go` used `anthropic.F()` wrappers for optional fields | v1.x uses direct struct field assignment | v1.0.0+ (2025) | No `anthropic.F()` needed for required fields; cleaner params struct |
| Streaming via raw `net/http` + manual SSE | `ssestream.Stream[T]` generic | SDK v0.1.0+ | SSE parsing, error events, keepalives handled by SDK |

**Deprecated/outdated:**
- `anthropic.F()` field wrappers: Still present in SDK but not required for `MessageNewParams.Messages`, `Model`, `MaxTokens` in v1.27.1. The examples use direct assignment.

---

## Open Questions

1. **Model constant to use**
   - What we know: SDK provides `anthropic.ModelClaudeOpus4_6`, `anthropic.ModelClaudeSonnet4_5_20250929` and others as typed constants
   - What's unclear: Which model to default to for audit prompts — accuracy vs cost vs latency tradeoff
   - Recommendation: Default to `anthropic.ModelClaudeSonnet4_5_20250929` (current production Sonnet); make it overrideable via `--model` flag (can defer flag to Phase 4b or just hardcode for v1.0)

2. **MaxTokens per phase**
   - What we know: Diagnosis reports can be long (10 P-categories x many findings); 8192 may be too short for large codebases
   - What's unclear: Typical token count for a full diagnosis of a medium-sized React project
   - Recommendation: Start with 8192; Anthropic docs note SDK uses streaming by default for large `max_tokens` to avoid HTTP timeouts — not a concern since we're already streaming

3. **Fake client for integration tests**
   - What we know: The `internal/report` schema tests use fixtures; no fake Anthropic client exists in the repo
   - What's unclear: Best approach — interface mock vs HTTP test server vs `httptest.Server`
   - Recommendation: Use `httptest.NewServer` to serve a canned SSE response; inject the test server URL via `option.WithBaseURL()`. This tests the full streaming path without a live API key.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | CLI build | ✓ | 1.26.1 (darwin/arm64) | — |
| anthropic-sdk-go | CLI-05 streaming | not yet in go.mod | v1.27.1 available | `go get` in Wave 0 |
| ANTHROPIC_API_KEY | Live API calls in tests | not checked | — | httptest.Server stub for unit/integration tests; manual test for live smoke |

**Missing dependencies with no fallback:**
- None that block implementation. `anthropic-sdk-go` must be added to `go.mod` as first task.

**Missing dependencies with fallback:**
- `ANTHROPIC_API_KEY`: Integration tests use `httptest.Server` to avoid requiring a live key in CI.

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go `testing` package (stdlib) |
| Config file | none — standard `go test ./...` |
| Quick run command | `go test ./internal/...` |
| Full suite command | `go test ./...` |

### Phase Requirements to Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| CLI-05 | `NewStreaming` streams text and returns accumulated string | integration | `go test ./internal/claude/... -run TestStream` | No — Wave 0 gap |
| CLI-05 | Mid-stream SSE error exits non-zero | integration | `go test ./internal/claude/... -run TestStreamMidStreamError` | No — Wave 0 gap |
| CLI-05 | Pre-stream 4xx error (bad API key) exits non-zero | integration | `go test ./internal/claude/... -run TestStreamBadAPIKey` | No — Wave 0 gap |
| RPT-02 | diagnose command writes `.ui-audit/ui-audit-diagnosis.md` with all required headings | integration | `go test ./internal/cmd/... -run TestDiagnoseWritesReport` | No — Wave 0 gap |
| RPT-02 | redesign command writes `.ui-audit/ui-audit-redesign.md` with all required headings | integration | `go test ./internal/cmd/... -run TestRedesignWritesReport` | No — Wave 0 gap |
| RPT-02 | verify command writes `.ui-audit/ui-audit-verification.md` with all required headings | integration | `go test ./internal/cmd/... -run TestVerifyWritesReport` | No — Wave 0 gap |
| RPT-03 | Integration test: all heading constants present in CLI output files | integration | `go test ./internal/cmd/... -run TestReportSchemaParity` | No — Wave 0 gap |
| CLI-05 | `run` command chains all three phases, exits non-zero if any phase fails | integration | `go test ./internal/cmd/... -run TestRunChaining` | No — Wave 0 gap |

### Sampling Rate

- **Per task commit:** `go test ./internal/...`
- **Per wave merge:** `go test ./...`
- **Phase gate:** `go test ./...` green before `/gsd:verify-work`

### Wave 0 Gaps

- [ ] `internal/claude/client.go` — `NewClient(apiKey)` constructor
- [ ] `internal/claude/stream.go` — `Stream(ctx, client, params, w)` function
- [ ] `internal/claude/stream_test.go` — uses `httptest.Server` to serve canned SSE; covers happy path + mid-stream error
- [ ] `internal/cmd/diagnose_test.go` — integration test with fake HTTP server; asserts report file headings
- [ ] `internal/cmd/redesign_test.go` — same pattern for redesign
- [ ] `internal/cmd/verify_test.go` — same pattern for verify
- [ ] `internal/cmd/run_test.go` — tests sequential chaining

*(Existing `internal/report/schema_test.go` and `internal/detect/detect_test.go` pass and do not need changes.)*

---

## Sources

### Primary (HIGH confidence)
- `proxy.golang.org/github.com/anthropics/anthropic-sdk-go/@latest` — version v1.27.1 confirmed, published 2026-03-18
- `platform.claude.com/docs/en/api/messages-streaming` — SSE event types, error event format, Go streaming example (verified 2026-03-26)
- `github.com/anthropics/anthropic-sdk-go` — `packages/ssestream/ssestream.go` source: `case "error": s.err = ...` pattern; `message.go`: `NewStreaming` return type `*ssestream.Stream[MessageStreamEventUnion]`
- `github.com/anthropics/anthropic-sdk-go/examples/message-streaming/main.go` — canonical streaming loop pattern

### Secondary (MEDIUM confidence)
- `github.com/anthropics/anthropic-sdk-python/issues/1258` — documents status_code=200 on mid-stream errors (Python SDK); confirmed same behavior in Go via ssestream.go source inspection
- `x.com/pingToven/status/1994286079495532848` — community confirmation of 200 + mid-stream error pattern across SDKs

### Tertiary (LOW confidence)
- None

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — version verified against Go module proxy (2026-03-26)
- Architecture: HIGH — patterns derived from official SDK examples and source code
- Pitfalls: HIGH (mid-stream error): verified via ssestream.go source; MEDIUM (CWD, prompt embedding): inferred from design but not integration-tested yet
- Test approach: HIGH — httptest.Server pattern is well-established in Go stdlib

**Research date:** 2026-03-26
**Valid until:** 2026-04-26 (SDK fast-moving; re-verify model constants before plan execution if > 30 days)
