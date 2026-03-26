package claude_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/kenstott/ui-audit-skill/internal/claude"
)

// sseBody constructs a valid SSE stream body from the provided raw lines.
// Each argument is written verbatim; callers are responsible for correct
// event: / data: / blank-line formatting.
func sseBody(events string) string {
	return events
}

// TestStream verifies that a well-formed SSE stream with text deltas returns
// the accumulated text and writes it to the provided io.Writer with no error.
func TestStream(t *testing.T) {
	body := sseBody(
		"event: content_block_delta\n" +
			`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello "}}` + "\n\n" +
			"event: content_block_delta\n" +
			`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"world"}}` + "\n\n" +
			"event: message_stop\n" +
			`data: {"type":"message_stop"}` + "\n\n",
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	client := claude.NewClient("test-key", option.WithBaseURL(server.URL))

	params := anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_5_20250929,
		MaxTokens: 100,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("test")),
		},
	}

	var buf bytes.Buffer
	result, err := claude.Stream(context.Background(), client, params, &buf)

	if err != nil {
		t.Fatalf("Stream returned unexpected error: %v", err)
	}
	if result != "Hello world" {
		t.Errorf("Stream returned %q; want %q", result, "Hello world")
	}
	if !strings.Contains(buf.String(), "Hello world") {
		t.Errorf("Writer output %q does not contain %q", buf.String(), "Hello world")
	}
}

// TestStreamMidStreamError verifies that a mid-stream SSE error event causes
// Stream to return a non-nil error containing "stream error".
func TestStreamMidStreamError(t *testing.T) {
	body := sseBody(
		"event: content_block_delta\n" +
			`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"partial"}}` + "\n\n" +
			"event: error\n" +
			`data: {"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}` + "\n\n",
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	client := claude.NewClient("test-key", option.WithBaseURL(server.URL))

	params := anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_5_20250929,
		MaxTokens: 100,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("test")),
		},
	}

	var buf bytes.Buffer
	_, err := claude.Stream(context.Background(), client, params, &buf)

	if err == nil {
		t.Fatal("Stream returned nil error; want non-nil error for mid-stream SSE error event")
	}
	if !strings.Contains(err.Error(), "stream error") {
		t.Errorf("Error %q does not contain %q", err.Error(), "stream error")
	}
}

// TestStreamBadAPIKey verifies that a pre-stream HTTP 401 response causes
// Stream to return a non-nil error.
func TestStreamBadAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`))
	}))
	defer server.Close()

	client := claude.NewClient("bad-key", option.WithBaseURL(server.URL))

	params := anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_5_20250929,
		MaxTokens: 100,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("test")),
		},
	}

	var buf bytes.Buffer
	_, err := claude.Stream(context.Background(), client, params, &buf)

	if err == nil {
		t.Fatal("Stream returned nil error; want non-nil error for HTTP 401 response")
	}
}
