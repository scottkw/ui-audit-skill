package claude

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
)

// DefaultModel is the Claude model used for all audit phases.
const DefaultModel = anthropic.ModelClaudeSonnet4_5_20250929

// DefaultMaxTokens is the default maximum token budget per API call.
const DefaultMaxTokens int64 = 8192

// Stream sends the given MessageNewParams to the Anthropic API using server-sent
// events streaming. Text deltas are written to w in real time and accumulated
// into the returned string. Returns an error if the HTTP call fails before
// streaming starts or if an error event is received mid-stream.
//
// Pattern: NewStreaming() returns only a *ssestream.Stream — no error return.
// Pre-stream errors (bad API key, 4xx) surface as stream.Err() on the first
// stream.Next() call. Mid-stream SSE error events (e.g. overloaded_error) also
// surface as stream.Err() after stream.Next() returns false.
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
