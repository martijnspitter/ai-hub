// Package config loads and validates hub server configuration.
//
// Precedence (lowest to highest): defaults < config file < environment (HUB_*) < command-line flags.
// Validation fails fast with every problem listed, each with a hint.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Config is the complete server configuration.
type Config struct {
	// Dev enables development mode: local login, loud banner, localhost only (ADR-0011).
	Dev bool `yaml:"dev"`
	// DevAllowNonLocal allows dev mode on a non-loopback address. Only for containers whose port is published on localhost.
	DevAllowNonLocal bool     `yaml:"dev_allow_non_local"`
	HTTP             HTTP     `yaml:"http"`
	Database         Database `yaml:"database"`
	Log              Log      `yaml:"log"`
}

// HTTP configures the HTTP listener.
type HTTP struct {
	// Addr is the listen address, e.g. 127.0.0.1:8080.
	Addr string `yaml:"addr"`
	// PublicURL is the externally visible base URL. Required outside dev mode.
	PublicURL string `yaml:"public_url"`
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
	return nil
}

func applyEnv(cfg *Config, lookup func(string) (string, bool)) error {
	strs := map[string]*string{
		"HUB_HTTP_ADDR":    &cfg.HTTP.Addr,
		"HUB_PUBLIC_URL":   &cfg.HTTP.PublicURL,
		"HUB_DATABASE_URL": &cfg.Database.URL,
		"HUB_LOG_LEVEL":    &cfg.Log.Level,
		"HUB_LOG_FORMAT":   &cfg.Log.Format,
	}
	for key, dst := range strs {
		if v, ok := lookup(key); ok {
			*dst = v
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
	return nil
}

func (c *Config) resolveDerived() {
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

	if c.Database.URL == "" {
		p = append(p, "database.url is required (set HUB_DATABASE_URL, e.g. postgres://user:pass@host:5432/hub)")
	}

	host, _, err := net.SplitHostPort(c.HTTP.Addr)
	if err != nil {
		p = append(p, fmt.Sprintf("http.addr %q is not host:port (e.g. 127.0.0.1:8080)", c.HTTP.Addr))
	} else if c.Dev && !c.DevAllowNonLocal && !isLoopback(host) {
		p = append(p, fmt.Sprintf("dev mode refuses to listen on %q: dev mode has no real authentication. "+
			"Bind to 127.0.0.1, or set HUB_DEV_ALLOW_NON_LOCAL=true only inside a container whose port is published on localhost", c.HTTP.Addr))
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
