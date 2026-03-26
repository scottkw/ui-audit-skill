package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var redesignCmd = &cobra.Command{
	Use:   "redesign",
	Short: "Run Phase 2: Redesign flagged components",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("ui-audit redesign: not yet implemented (Phase 4)")
		return nil
	},
}
