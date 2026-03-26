package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var diagnoseCmd = &cobra.Command{
	Use:   "diagnose",
	Short: "Run Phase 1: Diagnose UI issues",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("ui-audit diagnose: not yet implemented (Phase 4)")
		return nil
	},
}
