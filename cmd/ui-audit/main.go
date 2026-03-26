package main

import (
	"os"

	"github.com/kenstott/ui-audit-skill/internal/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
