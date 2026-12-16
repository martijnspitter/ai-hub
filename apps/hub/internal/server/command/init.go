package command

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/exitcode"
)

func newInitCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var (
		out, secretName string
		check           bool
	)
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Set up a hosted hub: public URL, Google sign-in, who may join, database",
		Long: `Set up a hosted hub, step by step at your terminal: its public URL, the two Google sign-in clients (with
the exact redirect URI to register), who may join (the allow-list), the database and the data directory (where artifacts' content is kept). It also generates the Web Push
(VAPID) key pair, so people can opt in to push notifications (delete both HUB_VAPID_* lines to turn push off), and the master key
(HUB_MASTER_KEY) that encrypts the credentials of connections such as GitHub: back it up, the hub can't read those credentials
without it. It writes the server's
configuration as HUB_* variables to an env file readable only by you (default: ~/.config/ai-hub/hub.env, the file
make dev loads; $HUB_CONFIG_DIR/hub.env when that's set), never into a git repository, and never prints a secret
back. With --kubernetes-secret it prints a Kubernetes Secret manifest to stdout instead (redirect it to a file or
kubectl apply -f -), for a container that reads it with envFrom.

Once the hub runs with that configuration, hub-server init --check --server <public URL> checks that it's ready
(/readyz), not in dev mode, and offers Google sign-in.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if check {
				return checkHostedHub(cmd.Context(), serverURL(opts.server), opts.json, stdout)
			}
			if opts.json {
				return &exitError{code: exitcode.Usage, msg: "hub-server init is interactive and has no --json output", hint: "hub-server init --check --json checks a running hub"}
			}
			if !opts.sys.interactive(stdin) {
				return &exitError{code: exitcode.Usage, msg: "hub-server init asks its questions at a terminal", hint: "run it yourself in a terminal"}
			}
			if secretName != "" && opts.stdoutIsTerminal {
				return &exitError{
					code: exitcode.Usage, msg: "the Kubernetes Secret holds secrets: refusing to print it to the terminal",
					hint: "redirect it: hub-server init --kubernetes-secret " + secretName + " > hub-secret.yaml (or | kubectl apply -f -)",
				}
			}
			s := &initSession{
				p:    &prompter{in: bufio.NewReader(stdin), stdin: stdin, out: stderr, readSecret: opts.sys.readSecret},
				out:  stdout,
				opts: opts,
			}
			return s.run(cmd.Context(), out, secretName)
		},
	}
	cmd.Flags().StringVar(&out, "out", "", "env file to write (default ~/.config/ai-hub/hub.env)")
	cmd.Flags().StringVar(&secretName, "kubernetes-secret", "", "print a Kubernetes Secret with this name to stdout instead of writing a file")
	cmd.Flags().BoolVar(&check, "check", false, "only check the hub at --server ($HUB_SERVER): ready, not in dev mode, Google sign-in")
	cmd.MarkFlagsMutuallyExclusive("out", "kubernetes-secret")
	return cmd
}

// errNotTerminal is readSecret's answer when stdin isn't a terminal it can turn echo off on.
var errNotTerminal = errors.New("not a terminal")

// readHiddenLine reads one line from the terminal r without echoing it, for secrets.
func readHiddenLine(r io.Reader) (string, error) {
	f, ok := r.(interface{ Fd() uintptr })
	if !ok || !term.IsTerminal(f.Fd()) {
		return "", errNotTerminal
	}
	b, err := term.ReadPassword(f.Fd())
	return string(b), err
}

// stdoutIsTerminal reports whether w is a terminal someone reads.
func stdoutIsTerminal(w io.Writer) bool {
	f, ok := w.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(f.Fd())
}

// errInitCancelled ends hub-server init when the person stops answering (Ctrl-D).
var errInitCancelled = &exitError{code: exitcode.Error, msg: "cancelled: nothing written"}

// prompter asks questions on out (stderr, so stdout stays for the Kubernetes Secret) and reads the answers from in.
type prompter struct {
	in         *bufio.Reader
	stdin      io.Reader
	out        io.Writer
	readSecret func(io.Reader) (string, error) // without echo; nil or errNotTerminal: read like any answer
}

func (p *prompter) say(format string, args ...any) {
	_, _ = fmt.Fprintf(p.out, format, args...)
}

// ask asks question and returns the trimmed answer, or def for an empty one.
func (p *prompter) ask(question, def string) (string, error) {
	if def != "" {
		p.say("%s [%s]: ", question, def)
	} else {
		p.say("%s: ", question)
	}
	line, err := p.in.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || line == "") {
		if errors.Is(err, io.EOF) {
			p.say("\n")
			return "", errInitCancelled
		}
		return "", err
	}
	if answer := strings.TrimSpace(line); answer != "" {
		return answer, nil
	}
	return def, nil
}

// askUntil asks until valid accepts the answer (it returns why not, or "").
func (p *prompter) askUntil(question, def string, valid func(string) string) (string, error) {
	for {
		answer, err := p.ask(question, def)
		if err != nil {
			return "", err
		}
		problem := valid(answer)
		if problem == "" {
			return answer, nil
		}
		p.say("  %s\n", problem)
	}
}

// askSecret asks for a secret without echoing it, and never shows it back.
func (p *prompter) askSecret(question string) (string, error) {
	for {
		p.say("%s (hidden): ", question)
		answer, err := "", errNotTerminal
		if p.readSecret != nil {
			answer, err = p.readSecret(p.stdin)
			if err == nil {
				p.say("\n")
			}
		}
		if errors.Is(err, errNotTerminal) {
			answer, err = p.in.ReadString('\n')
			if errors.Is(err, io.EOF) && answer != "" {
				err = nil
			}
		}
		if errors.Is(err, io.EOF) {
			p.say("\n")
			return "", errInitCancelled
		}
		if err != nil {
			return "", err
		}
		if answer = strings.TrimSpace(answer); answer != "" {
			return answer, nil
		}
		p.say("  required\n")
	}
}

// confirm asks a yes/no question; anything but yes is no.
func (p *prompter) confirm(question string) (bool, error) {
	answer, err := p.ask(question+" [y/N]", "")
	if err != nil {
		return false, err
	}
	a := strings.ToLower(answer)
	return a == "y" || a == "yes", nil
}

// hubSetting is one HUB_* variable of the server configuration (internal/server/platform/config).
type hubSetting struct {
	name, value string
	secret      bool // never shown back
}

type initSession struct {
	p    *prompter
	out  io.Writer
	opts *options
}

func (s *initSession) run(ctx context.Context, outPath, secretName string) error {
	p := s.p
	var path string
	if secretName == "" {
		var err error
		if path, err = envFilePath(outPath); err != nil {
			return err
		}
		if err := refuseInsideGitRepo(path); err != nil {
			return err
		}
		if _, err := os.Stat(path); err == nil {
			overwrite, err := p.confirm(path + " exists. Replace it?")
			if err != nil {
				return err
			}
			if !overwrite {
				return &exitError{code: exitcode.Error, msg: "cancelled: " + path + " is unchanged", hint: "pass --out to write another file"}
			}
		}
		p.say("hub-server init sets up a hosted hub and writes its configuration to %s (readable only by you).\n", path)
		p.say("To print a Kubernetes Secret instead: hub-server init --kubernetes-secret ai-hub > hub-secret.yaml\n")
	} else {
		p.say("hub-server init sets up a hosted hub and prints its configuration as the Kubernetes Secret %q to stdout.\n", secretName)
	}
	p.say("Nothing is sent anywhere, and secrets aren't shown back. Ctrl-D cancels.\n")

	settings, err := s.ask(secretName != "")
	if err != nil {
		return err
	}
	if err := validateSettings(settings); err != nil {
		return err
	}

	p.say("\nConfiguration:\n")
	for _, v := range settings {
		p.say("  %s=%s\n", v.name, shownValue(v))
	}
	if secretName != "" {
		if err := writeKubernetesSecret(s.out, secretName, settings); err != nil {
			return err
		}
		p.say("\nPrinted the Secret %q. Give the hub's container its variables with envFrom: [{secretRef: {name: %s}}].\n", secretName, secretName)
	} else {
		if err := writeEnvFile(path, settings); err != nil {
			return err
		}
		p.say("\nWrote %s (mode 0600). Start the hub with it, e.g. set -a; . %s; set +a; hub-server serve\n", path, path)
	}

	public := settingValue(settings, "HUB_PUBLIC_URL")
	p.say("Once it runs, check it with: hub-server init --check --server %s\n", public)
	checkNow, err := p.confirm("Is the hub already running with this configuration? Check it now?")
	if err != nil || !checkNow {
		return err
	}
	return checkHostedHub(ctx, public, false, p.out)
}

// ask walks through the questions and returns the settings in the order they're written.
func (s *initSession) ask(container bool) ([]hubSetting, error) {
	p := s.p
	p.say("\n1/6 Public URL: the address people (and their agents) reach the hub at, e.g. https://hub.acme.test\n")
	public, err := p.askUntil("Public URL", "", validPublicURL)
	if err != nil {
		return nil, err
	}
	public = strings.TrimRight(public, "/")
	defaultAddr := "127.0.0.1:8080"
	if container {
		defaultAddr = "0.0.0.0:8080"
	}
	p.say("The address the hub listens on: 0.0.0.0:8080 in a container, 127.0.0.1:8080 behind a reverse proxy on the same machine.\n")
	addr, err := p.ask("Listen address", defaultAddr)
	if err != nil {
		return nil, err
	}

	p.say("\n2/6 Google sign-in for the web app. In the Google Cloud console (https://console.cloud.google.com/), in your project:\n")
	p.say("  Google Auth Platform → Branding: the consent screen. Audience: Internal admits only your Workspace.\n")
	p.say("  Clients → Create client → Web application, with exactly this authorised redirect URI:\n")
	p.say("    %s/v1/auth/google/callback\n", public)
	webID, err := p.askUntil("Web client ID", "", required)
	if err != nil {
		return nil, err
	}
	webSecret, err := p.askSecret("Web client secret")
	if err != nil {
		return nil, err
	}

	p.say("\n3/6 Google sign-in for hub login (the device flow, no redirect URI):\n")
	p.say("  Clients → Create client → TVs and Limited Input devices.\n")
	deviceID, err := p.askUntil("Device client ID", "", required)
	if err != nil {
		return nil, err
	}
	deviceSecret, err := p.askSecret("Device client secret")
	if err != nil {
		return nil, err
	}

	p.say("\n4/6 Who may join: Google Workspace or email domains, and/or individual emails (comma-separated; at least one).\n")
	var domains, emails string
	for domains == "" && emails == "" {
		if domains, err = p.ask("Allowed domains, e.g. acme.test", ""); err != nil {
			return nil, err
		}
		if emails, err = p.ask("Allowed emails, e.g. anna@other.test", ""); err != nil {
			return nil, err
		}
		if domains == "" && emails == "" {
			p.say("  an allow-list is required: without one, any Google account could join\n")
		}
	}

	p.say("\n5/6 Database: a Postgres URL, e.g. postgres://hub:<password>@db.internal:5432/hub?sslmode=require\n")
	var database string
	for {
		if database, err = p.askSecret("Database URL"); err != nil {
			return nil, err
		}
		problem := validDatabaseURL(database)
		if problem == "" {
			break
		}
		p.say("  %s\n", problem)
	}

	p.say("\n6/6 Data directory: where the hub keeps what doesn't belong in the database: the content of designs and other artifacts, as files.\n")
	p.say("  A persistent volume in a container (the image's /var/lib/ai-hub); back it up together with the database.\n")
	dataDir, err := p.askUntil("Data directory", "/var/lib/ai-hub", validDataDir)
	if err != nil {
		return nil, err
	}

	// Web Push (#104) needs no questions: a fresh key pair, so that the opt-in in Settings works on a new hub. Without
	// the pair the hub runs fine and only the tab notifies (ADR-0009). Delete both lines to turn push off.
	vapidPrivate, vapidPublic, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return nil, fmt.Errorf("generate Web Push (VAPID) keys: %w", err)
	}

	// The master key (ADR-0037 decision 8) encrypts what the hub stores for its connections (the GitHub App's private key,
	// its webhook secret). Generated here so that setting up a connection works on a new hub; the operator backs it up
	// (without it those secrets can't be read again) and keeps older keys after it when rotating.
	masterKey, err := secretbox.Generate("k1")
	if err != nil {
		return nil, err
	}

	settings := []hubSetting{
		{name: "HUB_PUBLIC_URL", value: public},
		{name: "HUB_HTTP_ADDR", value: addr},
		{name: "HUB_DATABASE_URL", value: database, secret: true},
		{name: "HUB_DATA_DIR", value: dataDir},
		{name: "HUB_GOOGLE_CLIENT_ID", value: webID},
		{name: "HUB_GOOGLE_CLIENT_SECRET", value: webSecret, secret: true},
		{name: "HUB_GOOGLE_DEVICE_CLIENT_ID", value: deviceID},
		{name: "HUB_GOOGLE_DEVICE_CLIENT_SECRET", value: deviceSecret, secret: true},
		{name: "HUB_VAPID_PUBLIC_KEY", value: vapidPublic},
		{name: "HUB_VAPID_PRIVATE_KEY", value: vapidPrivate, secret: true},
		{name: "HUB_MASTER_KEY", value: secretbox.Format(masterKey), secret: true},
	}
	if domains != "" {
		settings = append(settings, hubSetting{name: "HUB_ALLOWED_DOMAINS", value: domains})
	}
	if emails != "" {
		settings = append(settings, hubSetting{name: "HUB_ALLOWED_EMAILS", value: emails})
	}
	return settings, nil
}

func required(answer string) string {
	if answer == "" {
		return "required"
	}
	return ""
}

// validPublicURL mirrors the server's rule (internal/server/platform/config): an absolute https URL outside dev mode.
func validPublicURL(answer string) string {
	u, err := url.Parse(answer)
	switch {
	case answer == "":
		return "required"
	case err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http"):
		return "not an absolute URL: e.g. https://hub.acme.test"
	case u.Scheme != "https":
		return "the hub needs https outside dev mode (Google sign-in and secure cookies): e.g. https://hub.acme.test"
	case u.Path != "" && u.Path != "/", u.RawQuery != "", u.Fragment != "":
		return "just the scheme and host, without a path: e.g. https://hub.acme.test"
	}
	return ""
}

// validDataDir mirrors the server's rule (internal/server/platform/config): an absolute path. Whether it exists and can be written
// is checked where the hub runs, which may be another machine: hub-server serve refuses to start otherwise.
func validDataDir(answer string) string {
	if !filepath.IsAbs(answer) {
		return "an absolute path, e.g. /var/lib/ai-hub"
	}
	return ""
}

func validDatabaseURL(answer string) string {
	u, err := url.Parse(answer)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		return "not a Postgres URL: e.g. postgres://hub:<password>@db.internal:5432/hub?sslmode=require"
	}
	return ""
}

// validateSettings runs the server's own configuration checks over the answers, as `hub-server serve` would.
func validateSettings(settings []hubSetting) error {
	_, err := config.Load(config.LoadOptions{LookupEnv: func(key string) (string, bool) {
		for _, v := range settings {
			if v.name == key {
				return v.value, true
			}
		}
		return "", false
	}})
	if err != nil {
		return &exitError{code: exitcode.Config, msg: err.Error(), hint: "run hub-server init again; nothing was written"}
	}
	return nil
}

func settingValue(settings []hubSetting, name string) string {
	for _, v := range settings {
		if v.name == name {
			return v.value
		}
	}
	return ""
}

// shownValue is how a setting appears on screen: secrets never do, a database URL only without its password.
func shownValue(v hubSetting) string {
	if !v.secret {
		return v.value
	}
	if v.name == "HUB_DATABASE_URL" {
		if u, err := url.Parse(v.value); err == nil {
			if u.User != nil {
				u.User = url.User(u.User.Username())
			}
			u.RawQuery = ""
			return u.String() + " (password and options hidden)"
		}
	}
	return "(set, hidden)"
}

// envFilePath is --out, else $HUB_CONFIG_DIR/hub.env, else ~/.config/ai-hub/hub.env (what make dev loads).
func envFilePath(out string) (string, error) {
	if out == "" {
		if dir := os.Getenv("HUB_CONFIG_DIR"); dir != "" {
			out = filepath.Join(dir, "hub.env")
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", &exitError{code: exitcode.Usage, msg: "no home directory to write hub.env to", hint: "pass --out"}
			}
			out = filepath.Join(home, ".config", "ai-hub", "hub.env")
		}
	}
	return filepath.Abs(out)
}

// refuseInsideGitRepo keeps the configuration, which holds secrets, out of every git working tree.
func refuseInsideGitRepo(path string) error {
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return &exitError{
				code: exitcode.Usage, msg: path + " is inside the git repository " + dir + ": the configuration holds secrets",
				hint: "write it outside any repository, e.g. --out ~/.config/ai-hub/hub.env",
			}
		}
		if filepath.Dir(dir) == dir {
			return nil
		}
	}
}

// writeEnvFile writes the settings as KEY=value lines, readable only by the owner. It writes a temporary file and
// renames it, so the file is never half-written or briefly readable by others.
func writeEnvFile(path string, settings []hubSetting) error {
	var b strings.Builder
	b.WriteString("# AI Hub server configuration, written by hub-server init on " + time.Now().UTC().Format("2006-01-02") + ".\n")
	b.WriteString("# It holds secrets: keep it readable only by you, and out of git. Load it with: set -a; . <this file>; set +a\n")
	for _, v := range settings {
		b.WriteString(v.name + "=" + shellQuote(v.value) + "\n")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".hub.env-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(b.String()); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// shellQuote quotes v for a shell (and systemd's EnvironmentFile) when it has anything but plain characters.
func shellQuote(v string) string {
	safe := func(r rune) bool {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_.,:/@+%=", r)
	}
	if v != "" && strings.IndexFunc(v, func(r rune) bool { return !safe(r) }) < 0 {
		return v
	}
	return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'"
}

// writeKubernetesSecret prints the settings as a Secret manifest. Values are JSON strings, which YAML reads as-is.
func writeKubernetesSecret(w io.Writer, name string, settings []hubSetting) error {
	var b strings.Builder
	b.WriteString("# AI Hub server configuration, written by hub-server init. It holds secrets: apply it, don't commit it.\n")
	b.WriteString("#   kubectl apply -f <this file>; the hub's container: envFrom: [{secretRef: {name: " + name + "}}]\n")
	b.WriteString("apiVersion: v1\nkind: Secret\nmetadata:\n")
	quotedName, _ := json.Marshal(name)
	b.WriteString("  name: " + string(quotedName) + "\ntype: Opaque\nstringData:\n")
	for _, v := range settings {
		quoted, err := json.Marshal(v.value)
		if err != nil {
			return err
		}
		b.WriteString("  " + v.name + ": " + string(quoted) + "\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// hubCheck is what hub-server init --check found out about a running hub.
type hubCheck struct {
	Server         string   `json:"server"`
	Ready          bool     `json:"ready"`
	Dev            bool     `json:"dev"`
	LoginProviders []string `json:"login_providers"`
	OK             bool     `json:"ok"`
}

// checkHostedHub checks that the hub at server is ready (/readyz), not in dev mode, and offers only Google sign-in.
func checkHostedHub(ctx context.Context, server string, asJSON bool, w io.Writer) error {
	res := hubCheck{Server: server, LoginProviders: []string{}}
	readyErr := httpserver.Probe(ctx, server+"/readyz")
	res.Ready = readyErr == nil
	anon, err := client.NewClientWithResponses(server + "/v1")
	if err != nil {
		return &exitError{code: exitcode.Usage, msg: err.Error()}
	}
	info, err := anon.GetServerInfoWithResponse(ctx)
	if err != nil {
		return unreachable(server, err)
	}
	if info.JSON200 == nil {
		return problemError(info.ApplicationproblemJSONDefault, info.StatusCode())
	}
	res.Dev = info.JSON200.Dev
	providers, err := anon.ListLoginProvidersWithResponse(ctx)
	if err != nil {
		return unreachable(server, err)
	}
	if providers.JSON200 == nil {
		return problemError(providers.ApplicationproblemJSONDefault, providers.StatusCode())
	}
	google := false
	for _, lp := range providers.JSON200.Data {
		res.LoginProviders = append(res.LoginProviders, lp.Id)
		google = google || lp.Id == "google"
	}
	res.OK = res.Ready && !res.Dev && google
	if asJSON {
		if err := json.NewEncoder(w).Encode(res); err != nil {
			return err
		}
	} else {
		mark := func(ok bool) string {
			if ok {
				return "✓"
			}
			return "✗"
		}
		readiness := "ready (/readyz)"
		if readyErr != nil {
			readiness = "not ready: " + readyErr.Error()
		}
		mode := "production mode"
		if res.Dev {
			mode = "dev mode: no real authentication; a hosted hub must not run with --dev or HUB_DEV=true"
		}
		signIn := "Google sign-in"
		if !google {
			signIn = "no Google sign-in: set HUB_GOOGLE_CLIENT_ID and HUB_GOOGLE_CLIENT_SECRET"
		}
		_, _ = fmt.Fprintf(w, "hub at %s\n  %s %s\n  %s %s\n  %s %s\n", server,
			mark(res.Ready), readiness, mark(!res.Dev), mode, mark(google), signIn)
	}
	if !res.OK {
		return &exitError{
			code: exitcode.Config, msg: "the hub at " + server + " isn't set up for a team yet",
			hint: "fix what's marked ✗ in its configuration (hub-server init writes one) and restart it",
		}
	}
	return nil
}

func unreachable(server string, err error) error {
	return &exitError{
		code: exitcode.Unavailable, msg: "cannot reach hub at " + server + ": " + err.Error(),
		hint: "check the address and that the hub is running, or pass --server / set HUB_SERVER",
	}
}

// problemError turns an API problem into an error with the API's hint.
func problemError(p *client.Problem, status int) error {
	if p == nil {
		return &exitError{code: exitcode.Error, msg: fmt.Sprintf("unexpected response status %d", status)}
	}
	hint := ""
	if p.Hint != nil {
		hint = *p.Hint
	}
	return &exitError{code: exitcode.Error, msg: p.Title + " (" + p.Code + ")", hint: hint}
}
