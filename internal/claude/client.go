// Package claude provides the shared Anthropic API client, streaming loop, and
// prompt builders for the ui-audit CLI. All three audit phases (diagnose,
// redesign, verify) delegate to this package to avoid duplicating streaming logic.
package claude

import (
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// NewClient constructs an Anthropic client with the given API key.
// Additional options (e.g. option.WithBaseURL for testing) may be appended.
func NewClient(apiKey string, opts ...option.RequestOption) *anthropic.Client {
	allOpts := append([]option.RequestOption{option.WithAPIKey(apiKey)}, opts...)
	client := anthropic.NewClient(allOpts...)
	return &client
}
