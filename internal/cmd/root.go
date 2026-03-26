// Package cmd implements the Cobra command tree for the ui-audit CLI.
package cmd

import (
	"github.com/kenstott/ui-audit-skill/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ui-audit",
	Short: "UI/UX audit tool — diagnose, redesign, verify",
	Long: `Runs a structured three-phase UI/UX audit against any frontend codebase.

The audit cycle: diagnose against evidence-based UX rules, redesign with
intentional aesthetics, verify no regressions.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip API key gate for config subcommands and help — bootstrapping deadlock avoidance.
		if isConfigCommand(cmd) {
			return nil
		}
		_, err := config.ResolveAPIKey()
		return err
	},
}

// isConfigCommand returns true if cmd or any ancestor is named "config".
// This prevents the API key gate from triggering on config get/set commands.
func isConfigCommand(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		if c.Name() == "config" {
			return true
		}
	}
	return false
}

// Execute runs the root command and returns any error.
func Execute() error {
	return rootCmd.Execute()
}

// SetVersion sets the version information for the root command.
// Called from main.go with values injected by GoReleaser ldflags.
func SetVersion(version, commit, date string) {
	rootCmd.Version = version
}

func init() {
	rootCmd.AddCommand(runCmd, diagnoseCmd, redesignCmd, verifyCmd, configCmd)
}
