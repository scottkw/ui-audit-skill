package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run the full three-phase audit (diagnose, redesign, verify)",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("ui-audit run: not yet implemented (Phase 4)")
		return nil
	},
}
