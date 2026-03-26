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

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run the full three-phase audit (diagnose, redesign, verify)",
	RunE:  runFull,
}

func runFull(cmd *cobra.Command, args []string) error {
	fmt.Println("=== Phase 1: Diagnose ===")
	if err := runDiagnose(cmd, args); err != nil {
		return fmt.Errorf("diagnose failed: %w", err)
	}
	fmt.Println("\n=== Phase 2: Redesign ===")
	if err := runRedesign(cmd, args); err != nil {
		return fmt.Errorf("redesign failed: %w", err)
	}
	fmt.Println("\n=== Phase 3: Verify ===")
	if err := runVerify(cmd, args); err != nil {
		return fmt.Errorf("verify failed: %w", err)
	}
	fmt.Println("\n=== Writing Summary ===")
	return writeSummary(cmd)
}

func writeSummary(cmd *cobra.Command) error {
	apiKey, err := config.ResolveAPIKey()
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}
	framework := detect.Detect(cwd)

	reportDir := filepath.Join(cwd, ".ui-audit")

	diagContent, err := os.ReadFile(filepath.Join(reportDir, "ui-audit-diagnosis.md"))
	if err != nil {
		return fmt.Errorf("reading diagnosis report: %w", err)
	}
	redesignContent, err := os.ReadFile(filepath.Join(reportDir, "ui-audit-redesign.md"))
	if err != nil {
		return fmt.Errorf("reading redesign report: %w", err)
	}
	verifyContent, err := os.ReadFile(filepath.Join(reportDir, "ui-audit-verification.md"))
	if err != nil {
		return fmt.Errorf("reading verification report: %w", err)
	}

	var clientOpts []option.RequestOption
	if baseURL := os.Getenv("ANTHROPIC_BASE_URL"); baseURL != "" {
		clientOpts = append(clientOpts, option.WithBaseURL(baseURL))
	}
	client := claude.NewClient(apiKey, clientOpts...)

	prompt := claude.SummaryPrompt(
		string(framework.Framework), cwd,
		string(diagContent), string(redesignContent), string(verifyContent),
	)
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

	return os.WriteFile(filepath.Join(reportDir, "ui-audit-summary.md"), []byte(result), 0644)
}
