// Command hub is the single AI Hub binary: server, daemon, TUI and CLI (ADR-0014).
package main

import (
	"os"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
