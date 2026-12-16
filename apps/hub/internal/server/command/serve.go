package command

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/logging"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/exitcode"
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
HUB_DATABASE_URL, HUB_DATA_DIR, HUB_LOG_LEVEL, HUB_LOG_FORMAT, HUB_METRICS_ADDR.

Data directory (ADR-0039): HUB_DATA_DIR is an absolute path to a directory the hub owns, where the content of artifacts (designs
agents post) is kept as files. It must exist and be writable, or the hub refuses to start and /readyz fails. A volume in Docker and
Kubernetes (the image sets /var/lib/ai-hub). Back it up together with the database (deploy/README.md).

Metrics (#294): with HUB_METRICS_ADDR=127.0.0.1:9090 an internal listener serves GET /metrics (Prometheus text). Unset: no
metrics, and never on the public port.

Web Push (#104): with HUB_VAPID_PUBLIC_KEY and HUB_VAPID_PRIVATE_KEY (hub-server init generates the pair) people can opt
in to push notifications in the browser; without them push is off and the hub works the same. The private key is read
from the environment only and is never logged or served. Push services (FCM, Mozilla, Apple) must be reachable over https.

Connections (ADR-0037, #423): with HUB_MASTER_KEY (or HUB_MASTER_KEY_FILE; hub-server init generates one) an admin can connect the org
to GitHub (hub admin connections create github). The key encrypts the connection's credentials in the database; keep a backup:
without it they can't be read again. Without a key the hub runs the same and refuses to set a connection up. Never logged or served.
GitHub's webhooks need the hub's public HTTPS URL: POST /v1/webhooks/github (deploy/README.md).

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
				return &exitError{code: exitcode.Config, msg: err.Error(), hint: "run `hub-server serve --help` for configuration options"}
			}
			logger, err := logging.New(stderr, cfg.Log.Level, cfg.Log.Format)
			if err != nil {
				return &exitError{code: exitcode.Config, msg: err.Error()}
			}
			for _, w := range cfg.Warnings {
				logger.Warn(w)
			}
			if cfg.Dev {
				printDevBanner(stderr, cfg)
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			err = server.Run(ctx, cfg, logger)
			var newer *db.SchemaNewerError
			if errors.As(err, &newer) {
				return &exitError{code: exitcode.Conflict, msg: newer.Error(), hint: newer.Hint()}
			}
			return err
		},
	}
	cmd.Flags().StringVar(&file, "config", "", "path to a YAML config file")
	cmd.Flags().BoolVar(&dev, "dev", false, "development mode: local login, localhost only (never expose)")
	cmd.Flags().StringVar(&addr, "addr", "", "listen address, e.g. 127.0.0.1:8080")
	return cmd
}

func printDevBanner(w io.Writer, cfg config.Config) {
	login := "Google sign-in"
	switch {
	case cfg.DevLoginEnabled() && (cfg.Auth.Google.WebEnabled() || cfg.Auth.Google.DeviceEnabled()):
		login = "Google sign-in + DEV LOGIN (email only, anyone can be anyone)"
	case cfg.DevLoginEnabled():
		login = "DEV LOGIN only (email only, no real authentication)"
	}
	allow := "anyone with a Google account"
	if len(cfg.Auth.AllowedDomains)+len(cfg.Auth.AllowedEmails) > 0 {
		allow = fmt.Sprintf("allow-list (%d domain(s), %d email(s))", len(cfg.Auth.AllowedDomains), len(cfg.Auth.AllowedEmails))
	}
	lines := []string{
		"AI HUB · DEV MODE · localhost only, plain-http cookies",
		"Sign-in: " + login,
	}
	if cfg.Auth.Google.WebEnabled() || cfg.Auth.Google.DeviceEnabled() {
		lines = append(lines, "Who may join via Google: "+allow)
	}
	if cfg.DevLoginEnabled() {
		lines = append(lines, "Never expose this hub. HUB_DEV_LOGIN=false turns dev login off.")
	}
	width := 0
	for _, l := range lines {
		width = max(width, utf8.RuneCountInString(l))
	}
	_, _ = fmt.Fprintf(w, "\n  ┌%s┐\n", strings.Repeat("─", width+4))
	for _, l := range lines {
		_, _ = fmt.Fprintf(w, "  │  %s%s  │\n", l, strings.Repeat(" ", width-utf8.RuneCountInString(l)))
	}
	_, _ = fmt.Fprintf(w, "  └%s┘\n\n", strings.Repeat("─", width+4))
}

func newHealthcheckCmd() *cobra.Command {
	var url string
	cmd := &cobra.Command{
		Use:   "healthcheck",
		Short: "Exit 0 if the hub at --url is ready (for container health checks)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := httpserver.Probe(cmd.Context(), url); err != nil {
				return &exitError{code: exitcode.Error, msg: "hub is not ready: " + err.Error()}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&url, "url", "http://127.0.0.1:8080/readyz", "readiness URL to probe")
	return cmd
}
