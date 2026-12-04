// Command hub-server is the AI Hub server: the API and the embedded web app (ADR-0031). People and agents install hub.
package main

import (
	"os"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/command"
)

func main() {
	os.Exit(command.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
