// Command hub-seed fills a dev-mode hub with a demo organisation (make seed, make preview). It is a development tool:
// it signs people in with dev login, so it only works against a hub started with --dev.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/seed"
)

func main() { os.Exit(run()) }

func run() int {
	server := flag.String("server", "http://127.0.0.1:8080", "base URL of the dev-mode hub to seed")
	hold := flag.Bool("hold", false, "stay running and keep the demo agents' runners connected until interrupted")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	res, err := seed.Run(ctx, seed.Config{Server: *server, Out: os.Stdout})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	defer res.Close()
	if *hold {
		fmt.Println("holding the demo runners connected; Ctrl-C to stop")
		if err := res.Hold(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}
	}
	return 0
}
