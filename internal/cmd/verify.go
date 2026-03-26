package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Run Phase 3: Verify no regressions",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("ui-audit verify: not yet implemented (Phase 4)")
		return nil
	},
}
