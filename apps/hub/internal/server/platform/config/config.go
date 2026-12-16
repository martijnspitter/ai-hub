// Package config loads and validates hub server configuration.
//
// Precedence (lowest to highest): defaults < config file < environment (HUB_*) < command-line flags.
// Validation fails fast with every problem listed, each with a hint.
package config

import (
	"bytes"
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
)

// Config is the complete server configuration.
type Config struct {
	// Dev enables development mode: local login, loud banner, localhost only (ADR-0011).
	Dev bool `yaml:"dev"`
	// DevAllowNonLocal allows dev mode on a non-loopback address. Only for containers whose port is published on localhost.
	DevAllowNonLocal bool     `yaml:"dev_allow_non_local"`
	HTTP             HTTP     `yaml:"http"`
	Database         Database `yaml:"database"`
	// DataDir is the directory the hub owns for what doesn't belong in Postgres: the content of artifacts, as files
	// under blobs/sha256/ (HUB_DATA_DIR, ADR-0039). A volume in Docker and Kubernetes (/var/lib/ai-hub in the image), a folder
	// under the user's data directory for `make dev`. It must exist and be writable, or the hub refuses to start and /readyz
	// fails. Back it up with the database: a dump without it restores artifacts whose content answers 410.
	DataDir string  `yaml:"data_dir"`
	Log     Log     `yaml:"log"`
	Auth    Auth    `yaml:"auth"`
	Limits  Limits  `yaml:"limits"`
	Push    Push    `yaml:"push"`
	Secrets Secrets `yaml:"secrets"`
	// Warnings are what Load found worth saying about the configuration without refusing it (a setting that is ignored
	// now, #770); the server logs them at start.
	Warnings []string `yaml:"-"`
}

// Secrets configures the master key that encrypts what the hub stores for its connections (ADR-0037 decision 8). Without
// one the hub runs, and setting up a connection is refused with a hint (ADR-0002: connections are optional).
type Secrets struct {
	// MasterKey is the key text (HUB_MASTER_KEY): "<id>:<base64 of 32 random bytes>", the current key first, then any
	// earlier keys, comma separated, so that secrets sealed under them still open while keys rotate. Never part of any output.
	MasterKey string `yaml:"-"`
	// MasterKeyFile is a file holding the same text, one entry per line (HUB_MASTER_KEY_FILE), for secrets mounted as files.
	MasterKeyFile string `yaml:"master_key_file"`
	// GitHubAPIURL is the GitHub API the hub calls as the org's GitHub App (HUB_GITHUB_API_URL): https://api.github.com when
	// empty; a GitHub Enterprise Server hub sets its own (https://github.acme.test/api/v3).
	GitHubAPIURL string `yaml:"github_api_url"`
	// LinearAPIURL is the Linear GraphQL endpoint the hub reads with the org's API key (HUB_LINEAR_API_URL): Linear's own when empty.
	LinearAPIURL string `yaml:"linear_api_url"`
}

// Keys reads the master keys: none when neither is set. The error never contains key material.
func (s Secrets) Keys() ([]secretbox.Key, error) {
	text := s.MasterKey
	if s.MasterKeyFile != "" {
		raw, err := os.ReadFile(s.MasterKeyFile)
		if err != nil {
			return nil, fmt.Errorf("secrets.master_key_file (HUB_MASTER_KEY_FILE): %w", err)
		}
		text = string(raw)
	}
	keys, err := secretbox.Parse(text)
	if err != nil {
		return nil, fmt.Errorf("HUB_MASTER_KEY: %w", err)
	}
	return keys, nil
}

// Push configures Web Push (#104, ADR-0009): off unless the operator sets both VAPID keys, which `hub-server init`
// generates. The private key is a secret like the Google client secrets: environment only, never logged or served.
type Push struct {
	// VAPIDPublicKey is the public key browsers subscribe with (HUB_VAPID_PUBLIC_KEY), base64url.
	VAPIDPublicKey string `yaml:"vapid_public_key"`
	// VAPIDPrivateKey signs the pushes (HUB_VAPID_PRIVATE_KEY), base64url. Never part of any output.
	VAPIDPrivateKey string `yaml:"-"`
	// EgressProxy is set when the hub reaches the push services through an egress proxy (HTTPS_PROXY): the proxy then
	// decides which addresses may be called, so the notifier does not refuse non-public ones itself.
	EgressProxy bool `yaml:"-"`
}

// Enabled reports whether the hub sends Web Push.
func (p Push) Enabled() bool { return p.VAPIDPublicKey != "" && p.VAPIDPrivateKey != "" }

// ValidateVAPID checks that the private key is a P-256 key and the public key is its public half, so a swapped or
// truncated pair fails at start instead of at the first push. The error never contains either key.
func ValidateVAPID(publicKey, privateKey string) error {
	decode := func(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "=")) }
	priv, err := decode(privateKey)
	if err != nil {
		return errors.New("HUB_VAPID_PRIVATE_KEY is not base64url")
	}
	pub, err := decode(publicKey)
	if err != nil {
		return errors.New("HUB_VAPID_PUBLIC_KEY is not base64url")
	}
	k, err := ecdh.P256().NewPrivateKey(priv)
	if err != nil {
		return errors.New("HUB_VAPID_PRIVATE_KEY is not a P-256 key (32 bytes, base64url)")
	}
	if !bytes.Equal(k.PublicKey().Bytes(), pub) {
		return errors.New("HUB_VAPID_PUBLIC_KEY does not belong to HUB_VAPID_PRIVATE_KEY")
	}
	return nil
}

// Limits are the hub's rate limits (#95).
type Limits struct {
	// AgentWritesPerMinute is how many writes (POST) each agent token may make a minute (HUB_AGENT_RATE_LIMIT);
	// 0 turns the limit off. Kept in memory: one hub replica.
	AgentWritesPerMinute int `yaml:"agent_writes_per_minute"`
	// MaxSubAgents is ignored (#770): the hub no longer caps the sub-agents at work at once, the owner's swarm setting
	// decides (default 4). Still read, with HUB_MAX_SUB_AGENTS, so an existing file or environment keeps loading; Load
	// says so in Config.Warnings. Removed in the next release.
	MaxSubAgents int `yaml:"max_sub_agents"`
	// SessionIdleEnd is how long a thread session may sit idle before the hub ends it as a safety net for runners that
	// are off or gone (HUB_SESSION_IDLE_END, #286). 0 turns the sweep off.
	SessionIdleEnd time.Duration `yaml:"session_idle_end"`
	// ThreadInactiveClose is how long an open thread with nothing open in it may stay quiet before the hub closes it
	// (HUB_THREAD_INACTIVE_CLOSE, #287). 0 turns the rule off.
	ThreadInactiveClose time.Duration `yaml:"thread_inactive_close"`
	// ThreadArchiveAfter is how long a thread stays closed before the hub archives it (HUB_THREAD_ARCHIVE_AFTER, #287).
	// 0 turns archiving off.
	ThreadArchiveAfter time.Duration `yaml:"thread_archive_after"`
}

// Auth configures how people sign in (ADR-0011). Dev login (email only, no real authentication) exists in dev
// mode only, and there it is on by default only while Google sign-in isn't configured.
type Auth struct {
	// DevLogin forces dev login on or off in dev mode (HUB_DEV_LOGIN). Nil means: on unless Google is configured.
	DevLogin *bool  `yaml:"dev_login"`
	Google   Google `yaml:"google"`
	// AllowedDomains (and AllowedEmails) are the environment's allow-list: when either is set it wins over the list an
	// admin keeps in the database (ADR-0035) and that list is read-only. AllowedDomains admits people whose email domain or Google Workspace domain (`hd`) is listed, e.g. acme.test.
	AllowedDomains []string `yaml:"allowed_domains"`
	// AllowedEmails admits these people, whatever their domain. With both lists empty, any Google account may join
	// (allowed in dev mode only).
	AllowedEmails []string `yaml:"allowed_emails"`
}

// Google configures Google sign-in: a "Web application" OAuth client for the web app and a "TVs and Limited Input
// devices" client for `hub login` (the device flow). Redirect URI: <public URL>/v1/auth/google/callback.
type Google struct {
	ClientID           string `yaml:"client_id"`
	ClientSecret       string `yaml:"client_secret"`
	DeviceClientID     string `yaml:"device_client_id"`
	DeviceClientSecret string `yaml:"device_client_secret"`
	// Issuer overrides Google's OpenID Connect issuer, for tests against a fake Google. Not documented on purpose.
	Issuer string `yaml:"issuer"`
}

// DevLoginEnabled reports whether dev login (email only) is available: dev mode, and either asked for explicitly
// or no Google sign-in configured.
func (c Config) DevLoginEnabled() bool {
	if !c.Dev {
		return false
	}
	if c.Auth.DevLogin != nil {
		return *c.Auth.DevLogin
	}
	return !c.Auth.Google.WebEnabled() && !c.Auth.Google.DeviceEnabled()
}

// WebEnabled reports whether Google sign-in for the web app is configured.
func (g Google) WebEnabled() bool { return g.ClientID != "" && g.ClientSecret != "" }

// DeviceEnabled reports whether Google sign-in for the CLI (device flow) is configured.
func (g Google) DeviceEnabled() bool { return g.DeviceClientID != "" && g.DeviceClientSecret != "" }

// HTTP configures the HTTP listener.
type HTTP struct {
	// Addr is the listen address, e.g. 127.0.0.1:8080.
	Addr string `yaml:"addr"`
	// PublicURL is the externally visible base URL. Required outside dev mode.
	PublicURL string `yaml:"public_url"`
	// MetricsAddr is the internal listen address of GET /metrics (HUB_METRICS_ADDR, #294), e.g. 127.0.0.1:9090. Empty
	// (the default) serves no metrics at all. Never served on Addr.
	MetricsAddr string `yaml:"metrics_addr"`
}

// Database configures Postgres (ADR-0015).
type Database struct {
	URL string `yaml:"url"`
}

// Log configures structured logging.
type Log struct {
	Level  string `yaml:"level"`  // debug | info | warn | error
	Format string `yaml:"format"` // json | text (default: text in dev, json otherwise)
}

// Overrides are values set by command-line flags. Nil means "not set".
type Overrides struct {
	Dev  *bool
	Addr *string
}

// LoadOptions controls where configuration is read from.
type LoadOptions struct {
	File      string                          // optional YAML file
	LookupEnv func(key string) (string, bool) // defaults to os.LookupEnv
	Overrides Overrides
}

// Defaults returns the built-in defaults.
func Defaults() Config {
	return Config{
		HTTP: HTTP{Addr: "127.0.0.1:8080"},
		Log:  Log{Level: "info"},
		Limits: Limits{
			AgentWritesPerMinute: 60, SessionIdleEnd: 7 * 24 * time.Hour,
			ThreadInactiveClose: 14 * 24 * time.Hour, ThreadArchiveAfter: 48 * time.Hour,
		},
	}
}

// Load builds a validated Config.
func Load(opts LoadOptions) (Config, error) {
	cfg := Defaults()
	if opts.File != "" {
		if err := loadFile(&cfg, opts.File); err != nil {
			return Config{}, err
		}
	}
	lookup := opts.LookupEnv
	if lookup == nil {
		lookup = os.LookupEnv
	}
	if err := applyEnv(&cfg, lookup); err != nil {
		return Config{}, err
	}
	if opts.Overrides.Dev != nil {
		cfg.Dev = *opts.Overrides.Dev
	}
	if opts.Overrides.Addr != nil {
		cfg.HTTP.Addr = *opts.Overrides.Addr
	}
	cfg.resolveDerived()
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func loadFile(cfg *Config, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config file: %w", err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(cfg); err != nil {
		return fmt.Errorf("parse config file %s: %w", path, err)
	}
	if cfg.Limits.MaxSubAgents != 0 {
		cfg.Warnings = append(cfg.Warnings, "limits.max_sub_agents in the config file is ignored: the hub no longer limits sub-agents, each owner sets how many run at once in My agent → Swarm settings (#770)")
	}
	return nil
}

func applyEnv(cfg *Config, lookup func(string) (string, bool)) error {
	strs := map[string]*string{
		"HUB_HTTP_ADDR":    &cfg.HTTP.Addr,
		"HUB_PUBLIC_URL":   &cfg.HTTP.PublicURL,
		"HUB_METRICS_ADDR": &cfg.HTTP.MetricsAddr,
		"HUB_DATABASE_URL": &cfg.Database.URL,
		"HUB_DATA_DIR":     &cfg.DataDir,
		"HUB_LOG_LEVEL":    &cfg.Log.Level,
		"HUB_LOG_FORMAT":   &cfg.Log.Format,

		"HUB_GOOGLE_CLIENT_ID":            &cfg.Auth.Google.ClientID,
		"HUB_GOOGLE_CLIENT_SECRET":        &cfg.Auth.Google.ClientSecret,
		"HUB_GOOGLE_DEVICE_CLIENT_ID":     &cfg.Auth.Google.DeviceClientID,
		"HUB_GOOGLE_DEVICE_CLIENT_SECRET": &cfg.Auth.Google.DeviceClientSecret,
		"HUB_GOOGLE_ISSUER":               &cfg.Auth.Google.Issuer,

		"HUB_GITHUB_API_URL":  &cfg.Secrets.GitHubAPIURL,
		"HUB_LINEAR_API_URL":  &cfg.Secrets.LinearAPIURL,
		"HUB_MASTER_KEY":      &cfg.Secrets.MasterKey,
		"HUB_MASTER_KEY_FILE": &cfg.Secrets.MasterKeyFile,

		"HUB_VAPID_PUBLIC_KEY":  &cfg.Push.VAPIDPublicKey,
		"HUB_VAPID_PRIVATE_KEY": &cfg.Push.VAPIDPrivateKey,
	}
	for key, dst := range strs {
		if v, ok := lookup(key); ok {
			*dst = v
		}
	}
	for _, key := range []string{"HTTPS_PROXY", "https_proxy"} {
		if v, ok := lookup(key); ok && v != "" {
			cfg.Push.EgressProxy = true
		}
	}
	lists := map[string]*[]string{
		"HUB_ALLOWED_DOMAINS": &cfg.Auth.AllowedDomains,
		"HUB_ALLOWED_EMAILS":  &cfg.Auth.AllowedEmails,
	}
	for key, dst := range lists {
		if v, ok := lookup(key); ok {
			*dst = splitList(v)
		}
	}
	bools := map[string]*bool{
		"HUB_DEV":                 &cfg.Dev,
		"HUB_DEV_ALLOW_NON_LOCAL": &cfg.DevAllowNonLocal,
	}
	for key, dst := range bools {
		v, ok := lookup(key)
		if !ok {
			continue
		}
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("%s=%q is not a boolean (use true or false)", key, v)
		}
		*dst = b
	}
	if v, ok := lookup("HUB_AGENT_RATE_LIMIT"); ok && strings.TrimSpace(v) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || n < 0 {
			return fmt.Errorf("HUB_AGENT_RATE_LIMIT=%q is not a number of writes a minute (0 turns the limit off)", v)
		}
		cfg.Limits.AgentWritesPerMinute = n
	}
	if v, ok := lookup("HUB_MAX_SUB_AGENTS"); ok && strings.TrimSpace(v) != "" {
		cfg.Warnings = append(cfg.Warnings, "HUB_MAX_SUB_AGENTS is ignored: the hub no longer limits sub-agents, each owner sets how many run at once in My agent → Swarm settings (#770)")
	}
	if v, ok := lookup("HUB_SESSION_IDLE_END"); ok && strings.TrimSpace(v) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(v))
		if err != nil || d < 0 {
			return fmt.Errorf("HUB_SESSION_IDLE_END=%q is not a duration like 168h (how long an idle session lives before the hub ends it; 0 turns it off)", v)
		}
		cfg.Limits.SessionIdleEnd = d
	}
	if v, ok := lookup("HUB_THREAD_INACTIVE_CLOSE"); ok && strings.TrimSpace(v) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(v))
		if err != nil || d < 0 {
			return fmt.Errorf("HUB_THREAD_INACTIVE_CLOSE=%q is not a duration like 336h (how long a thread with nothing open stays quiet before the hub closes it; 0 turns it off)", v)
		}
		cfg.Limits.ThreadInactiveClose = d
	}
	if v, ok := lookup("HUB_THREAD_ARCHIVE_AFTER"); ok && strings.TrimSpace(v) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(v))
		if err != nil || d < 0 {
			return fmt.Errorf("HUB_THREAD_ARCHIVE_AFTER=%q is not a duration like 48h (how long a thread stays closed before the hub archives it; 0 turns it off)", v)
		}
		cfg.Limits.ThreadArchiveAfter = d
	}
	if v, ok := lookup("HUB_DEV_LOGIN"); ok && strings.TrimSpace(v) != "" {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return fmt.Errorf("HUB_DEV_LOGIN=%q is not a boolean (use true or false)", v)
		}
		cfg.Auth.DevLogin = &b
	}
	return nil
}

// splitList splits a comma- or space-separated environment value.
func splitList(v string) []string {
	return strings.FieldsFunc(v, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
}

func (c *Config) resolveDerived() {
	for i, d := range c.Auth.AllowedDomains {
		c.Auth.AllowedDomains[i] = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(d)), "@")
	}
	for i, e := range c.Auth.AllowedEmails {
		c.Auth.AllowedEmails[i] = strings.ToLower(strings.TrimSpace(e))
	}
	if c.Log.Format == "" {
		if c.Dev {
			c.Log.Format = "text"
		} else {
			c.Log.Format = "json"
		}
	}
	if c.Dev && c.HTTP.PublicURL == "" {
		c.HTTP.PublicURL = "http://" + c.HTTP.Addr
	}
}

// ValidationError lists every configuration problem found.
type ValidationError struct {
	Problems []string
}

func (e *ValidationError) Error() string {
	return "invalid configuration:\n  - " + strings.Join(e.Problems, "\n  - ")
}

// Validate checks the configuration and refuses insecure combinations.
func (c Config) Validate() error {
	var p []string

	if !c.Dev && c.Auth.DevLogin != nil && *c.Auth.DevLogin {
		p = append(p, "auth.dev_login (HUB_DEV_LOGIN) only works in dev mode: dev login has no real authentication")
	}
	if c.Dev && !c.DevLoginEnabled() && !c.Auth.Google.WebEnabled() && !c.Auth.Google.DeviceEnabled() {
		p = append(p, "no way to sign in: dev login is off (HUB_DEV_LOGIN=false) and Google sign-in isn't configured")
	}

	if c.Database.URL == "" {
		p = append(p, "database.url is required (set HUB_DATABASE_URL, e.g. postgres://user:pass@host:5432/hub)")
	}

	switch {
	case c.DataDir == "":
		p = append(p, "data_dir (HUB_DATA_DIR) is required: the directory the hub keeps artifact content in, e.g. /var/lib/ai-hub "+
			"(a volume in Docker and Kubernetes; the container image sets it), or a folder you own with --dev")
	case !filepath.IsAbs(c.DataDir):
		p = append(p, fmt.Sprintf("data_dir (HUB_DATA_DIR) %q must be an absolute path: a relative one would follow the directory the hub is started from", c.DataDir))
	}

	host, _, err := net.SplitHostPort(c.HTTP.Addr)
	if err != nil {
		p = append(p, fmt.Sprintf("http.addr %q is not host:port (e.g. 127.0.0.1:8080)", c.HTTP.Addr))
	} else if c.Dev && !c.DevAllowNonLocal && !isLoopback(host) {
		p = append(p, fmt.Sprintf("dev mode refuses to listen on %q: dev mode has no real authentication. "+
			"Bind to 127.0.0.1, or set HUB_DEV_ALLOW_NON_LOCAL=true only inside a container whose port is published on localhost", c.HTTP.Addr))
	}

	if c.HTTP.MetricsAddr != "" {
		switch _, _, err := net.SplitHostPort(c.HTTP.MetricsAddr); {
		case err != nil:
			p = append(p, fmt.Sprintf("http.metrics_addr (HUB_METRICS_ADDR) %q is not host:port (e.g. 127.0.0.1:9090)", c.HTTP.MetricsAddr))
		case c.HTTP.MetricsAddr == c.HTTP.Addr:
			p = append(p, "http.metrics_addr (HUB_METRICS_ADDR) must differ from http.addr: metrics are never served on the public port")
		}
	}

	if !c.Dev {
		switch u, err := url.Parse(c.HTTP.PublicURL); {
		case c.HTTP.PublicURL == "":
			p = append(p, "http.public_url is required outside dev mode (set HUB_PUBLIC_URL, e.g. https://hub.example.com), or run with --dev")
		case err != nil || u.Host == "":
			p = append(p, fmt.Sprintf("http.public_url %q is not an absolute URL", c.HTTP.PublicURL))
		case u.Scheme != "https" && !isLoopback(u.Hostname()):
			p = append(p, fmt.Sprintf("http.public_url %q must use https outside dev mode", c.HTTP.PublicURL))
		}
	}

	p = append(p, c.Auth.problems(c.Dev)...)

	switch {
	case (c.Push.VAPIDPublicKey == "") != (c.Push.VAPIDPrivateKey == ""):
		p = append(p, "Web Push needs both HUB_VAPID_PUBLIC_KEY and HUB_VAPID_PRIVATE_KEY (hub-server init generates the pair), or neither")
	case c.Push.Enabled():
		if err := ValidateVAPID(c.Push.VAPIDPublicKey, c.Push.VAPIDPrivateKey); err != nil {
			p = append(p, err.Error())
		}
	}

	p = append(p, c.Secrets.problems()...)

	switch c.Log.Level {
	case "debug", "info", "warn", "error":
	default:
		p = append(p, fmt.Sprintf("log.level %q must be one of debug, info, warn, error", c.Log.Level))
	}
	switch c.Log.Format {
	case "json", "text":
	default:
		p = append(p, fmt.Sprintf("log.format %q must be json or text", c.Log.Format))
	}

	if len(p) > 0 {
		return &ValidationError{Problems: p}
	}
	return nil
}

func (a Auth) problems(dev bool) []string {
	var p []string
	g := a.Google
	if (g.ClientID == "") != (g.ClientSecret == "") {
		p = append(p, "Google sign-in needs both HUB_GOOGLE_CLIENT_ID and HUB_GOOGLE_CLIENT_SECRET (a \"Web application\" OAuth client)")
	}
	if (g.DeviceClientID == "") != (g.DeviceClientSecret == "") {
		p = append(p, "Google sign-in for the CLI needs both HUB_GOOGLE_DEVICE_CLIENT_ID and HUB_GOOGLE_DEVICE_CLIENT_SECRET "+
			"(a \"TVs and Limited Input devices\" OAuth client)")
	}
	if !dev && !g.WebEnabled() {
		p = append(p, "no login provider: outside dev mode the hub needs Google sign-in "+
			"(set HUB_GOOGLE_CLIENT_ID and HUB_GOOGLE_CLIENT_SECRET, see the README), or run with --dev")
	}
	if !dev && len(a.AllowedDomains) == 0 && len(a.AllowedEmails) == 0 {
		p = append(p, "no allow-list: outside dev mode set HUB_ALLOWED_DOMAINS (e.g. acme.test) and/or HUB_ALLOWED_EMAILS, "+
			"or any Google account could join this hub")
	}
	for _, d := range a.AllowedDomains {
		if d == "" || strings.Contains(d, "@") || !strings.Contains(d, ".") {
			p = append(p, fmt.Sprintf("allowed domain %q is not a domain (e.g. acme.test)", d))
		}
	}
	for _, e := range a.AllowedEmails {
		if local, domain, ok := strings.Cut(e, "@"); !ok || local == "" || !strings.Contains(domain, ".") {
			p = append(p, fmt.Sprintf("allowed email %q is not an email address (e.g. anna@acme.test)", e))
		}
	}
	return p
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// IsValidationError reports whether err is a configuration validation error.
func IsValidationError(err error) bool {
	var ve *ValidationError
	return errors.As(err, &ve)
}

// problems lists what is wrong with the secrets and connections settings.
func (s Secrets) problems() []string {
	var p []string
	if u := s.GitHubAPIURL; u != "" {
		if pu, err := url.Parse(u); err != nil || pu.Host == "" || pu.User != nil || (pu.Scheme != "https" && (pu.Scheme != "http" || !isLoopback(pu.Hostname()))) {
			p = append(p, "HUB_GITHUB_API_URL must be an https URL without credentials, e.g. https://github.acme.test/api/v3")
		}
	}
	if u := s.LinearAPIURL; u != "" {
		if pu, err := url.Parse(u); err != nil || pu.Host == "" || pu.User != nil || (pu.Scheme != "https" && (pu.Scheme != "http" || !isLoopback(pu.Hostname()))) {
			p = append(p, "HUB_LINEAR_API_URL must be an https URL without credentials, e.g. https://linear.acme.test/graphql")
		}
	}
	if s.MasterKey != "" && s.MasterKeyFile != "" {
		return append(p, "set HUB_MASTER_KEY or HUB_MASTER_KEY_FILE, not both")
	}
	if _, err := s.Keys(); err != nil {
		p = append(p, err.Error())
	}
	return p
}
