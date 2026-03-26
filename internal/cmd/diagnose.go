package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/kenstott/ui-audit-skill/internal/claude"
	"github.com/kenstott/ui-audit-skill/internal/config"
	"github.com/kenstott/ui-audit-skill/internal/detect"
	"github.com/spf13/cobra"
)

var diagnoseCmd = &cobra.Command{
	Use:   "diagnose",
	Short: "Run Phase 1: Diagnose UI issues",
	RunE:  runDiagnose,
}

func runDiagnose(cmd *cobra.Command, args []string) error {
	apiKey, err := config.ResolveAPIKey()
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}
	framework := detect.Detect(cwd)

	var clientOpts []option.RequestOption
	if baseURL := os.Getenv("ANTHROPIC_BASE_URL"); baseURL != "" {
		clientOpts = append(clientOpts, option.WithBaseURL(baseURL))
	}
	client := claude.NewClient(apiKey, clientOpts...)

	prompt := claude.DiagnosePrompt(string(framework.Framework), cwd)
	params := anthropic.MessageNewParams{
		Model:     claude.DefaultModel,
		MaxTokens: claude.DefaultMaxTokens,
		System:    []anthropic.TextBlockParam{{Text: claude.SystemPrompt, Type: "text"}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))},
	}

	result, err := claude.Stream(cmd.Context(), client, params, os.Stdout)
	if err != nil {
		return err
	}

	reportDir := filepath.Join(cwd, ".ui-audit")
	if err := os.MkdirAll(reportDir, 0755); err != nil {
		return fmt.Errorf("creating .ui-audit: %w", err)
	}
	return os.WriteFile(filepath.Join(reportDir, "ui-audit-diagnosis.md"), []byte(result), 0644)
}
