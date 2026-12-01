package cli

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/internal/platform/config"
	"github.com/martijnspitter/ai-hub/internal/platform/httpserver"
	"github.com/martijnspitter/ai-hub/internal/platform/logging"
	"github.com/martijnspitter/ai-hub/internal/server"
)

func newServeCmd(stderr io.Writer) *cobra.Command {
	var (
		file string
		dev  bool
		addr string
	)
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the hub server",
		Long: `Run the hub server.

Configuration precedence: defaults < --config file < HUB_* environment < flags.
Environment: HUB_DEV, HUB_DEV_ALLOW_NON_LOCAL, HUB_HTTP_ADDR, HUB_PUBLIC_URL,
HUB_DATABASE_URL, HUB_LOG_LEVEL, HUB_LOG_FORMAT.

Sign-in (ADR-0011): dev login in dev mode only. Google sign-in with HUB_GOOGLE_CLIENT_ID and
HUB_GOOGLE_CLIENT_SECRET (web app; redirect URI <public URL>/v1/auth/google/callback) and
HUB_GOOGLE_DEVICE_CLIENT_ID and HUB_GOOGLE_DEVICE_CLIENT_SECRET (hub login). Who may join:
HUB_ALLOWED_DOMAINS and/or HUB_ALLOWED_EMAILS (comma-separated). Outside dev mode the hub needs
Google sign-in and an allow-list.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var ov config.Overrides
			if cmd.Flags().Changed("dev") {
				ov.Dev = &dev
			}
			if cmd.Flags().Changed("addr") {
				ov.Addr = &addr
			}
			cfg, err := config.Load(config.LoadOptions{File: file, Overrides: ov})
			if err != nil {
				return &exitError{code: ExitConfig, msg: err.Error(), hint: "run `hub serve --help` for configuration options"}
			}
			logger, err := logging.New(stderr, cfg.Log.Level, cfg.Log.Format)
			if err != nil {
				return &exitError{code: ExitConfig, msg: err.Error()}
			}
			if cfg.Dev {
				printDevBanner(stderr)
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return server.Run(ctx, cfg, logger)
		},
	}
	cmd.Flags().StringVar(&file, "config", "", "path to a YAML config file")
	cmd.Flags().BoolVar(&dev, "dev", false, "development mode: local login, localhost only (never expose)")
	cmd.Flags().StringVar(&addr, "addr", "", "listen address, e.g. 127.0.0.1:8080")
	return cmd
}

func printDevBanner(w io.Writer) {
	_, _ = fmt.Fprint(w, `
  ┌──────────────────────────────────────────────────────────────┐
  │  AI HUB · DEV MODE                                           │
  │  Local login, no real authentication. Never expose this hub. │
  └──────────────────────────────────────────────────────────────┘

`)
}

func newHealthcheckCmd() *cobra.Command {
	var url string
	cmd := &cobra.Command{
		Use:   "healthcheck",
		Short: "Exit 0 if the hub at --url is ready (for container health checks)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := httpserver.Probe(cmd.Context(), url); err != nil {
				return &exitError{code: ExitError, msg: "hub is not ready: " + err.Error()}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&url, "url", "http://127.0.0.1:8080/readyz", "readiness URL to probe")
	return cmd
}
