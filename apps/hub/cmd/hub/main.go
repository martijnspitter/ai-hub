// Command hub is what people and agents install: the CLI, the runner (hub daemon) and the terminal UI (ADR-0031).
package main

import (
	"os"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
