package main

import (
	"os"

	"github.com/kenstott/ui-audit-skill/internal/cmd"
)

// Injected by GoReleaser ldflags at build time.
// Defaults are used during local `go build` without ldflags.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	cmd.SetVersion(version, commit, date)
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
