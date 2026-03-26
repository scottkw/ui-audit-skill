package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/kenstott/ui-audit-skill/internal/config"
	"github.com/kenstott/ui-audit-skill/internal/detect"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage ui-audit configuration",
}

var configGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Show current configuration and detected framework",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Display API key status.
		key, err := config.ResolveAPIKey()
		if err != nil {
			fmt.Printf("API key: (not set)\n")
		} else {
			source := "config file"
			if os.Getenv("ANTHROPIC_API_KEY") != "" {
				source = "ANTHROPIC_API_KEY env var"
			}
			fmt.Printf("API key: %s  (from %s)\n", config.MaskKey(key), source)
		}

		// Detect framework in working directory.
		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("getting working directory: %w", err)
		}
		result := detect.Detect(wd)
		if result.Framework == detect.Unknown {
			fmt.Printf("Framework: Unknown (no UI framework detected)\n")
		} else {
			fmt.Printf("Framework: %s\n", result.Framework)
			if len(result.Markers) > 0 {
				fmt.Printf("Markers: %s\n", strings.Join(result.Markers, ", "))
			}
		}
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <api-key>",
	Short: "Set the Anthropic API key",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.Save(args[0]); err != nil {
			return fmt.Errorf("saving API key: %w", err)
		}
		fmt.Println("API key saved to ~/.ui-audit/config")
		return nil
	},
}

func init() {
	configCmd.AddCommand(configGetCmd, configSetCmd)
}
