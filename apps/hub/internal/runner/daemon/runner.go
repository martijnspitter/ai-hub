package daemon

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/runnerauth"
)

// A runner (#11, ADR-0006, ADR-0011): `hub daemon login` registers this machine's Ed25519 public key for the
// owner's agent; the daemon then signs assertions with the private key, which never leaves the machine, and trades
// them for short-lived agent tokens instead of running on a long-lived one.

// RunnerKey is a registered runner's identity on this machine.
type RunnerKey struct {
	RunnerID   string
	InstanceID string // the hub's instance id: the audience of the runner's assertions
	PrivateKey ed25519.PrivateKey
}

// ErrRunnerRefused means the hub refused the runner's assertion: it was revoked, or its owner deactivated.
var ErrRunnerRefused = errors.New("the hub refused this runner: it was revoked, or its owner deactivated")

// refreshBefore is how long before its token expires the runner gets a new one.
const refreshBefore = 20 * time.Minute

// RunnerTokens gets the runner's short-lived agent tokens and refreshes them before they expire. Every new token is
// also written to TokenFile when there is one, which woken sessions read through HUB_TOKEN_FILE (a daemon that runs as
// a runner has none: its sessions get tokens of their own, ADR-0034).
type RunnerTokens struct {
	key       RunnerKey
	api       *client.ClientWithResponses // unauthenticated: the assertion is the credential
	tokenFile string
	now       func() time.Time

	mu      sync.Mutex
	token   string
	expires time.Time
}

// NewRunnerTokens creates the token source for key; api is a client without credentials for the hub.
func NewRunnerTokens(key RunnerKey, api *client.ClientWithResponses, tokenFile string) *RunnerTokens {
	return &RunnerTokens{key: key, api: api, tokenFile: tokenFile, now: time.Now}
}

// Token returns a token valid for at least refreshBefore when it can get one, else the current one while it still
// works. It fails with ErrRunnerRefused when the hub refuses the runner.
func (t *RunnerTokens) Token(ctx context.Context) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	if t.token != "" && t.expires.Sub(now) > refreshBefore {
		return t.token, nil
	}
	if err := t.refresh(ctx, now); err != nil {
		if t.token != "" && t.expires.After(now) && !errors.Is(err, ErrRunnerRefused) {
			return t.token, nil // the hub is briefly unreachable: the current token still works
		}
		return "", err
	}
	return t.token, nil
}

func (t *RunnerTokens) refresh(ctx context.Context, now time.Time) error {
	assertion, err := runnerauth.Sign(t.key.PrivateKey, t.key.RunnerID, t.key.InstanceID, now)
	if err != nil {
		return err
	}
	resp, err := t.api.CreateRunnerTokenWithResponse(ctx, client.RunnerTokenRequest{Assertion: assertion})
	switch {
	case err != nil:
		return err
	case resp.StatusCode() == client.StatusUnauthorized:
		return ErrRunnerRefused
	case resp.JSON201 == nil:
		return problemError("create_runner_token", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if t.tokenFile != "" { // none for a daemon that mints a token per session: the runner token stays out of reach of sessions
		if err := writePrivate(t.tokenFile, resp.JSON201.Token+"\n"); err != nil {
			return fmt.Errorf("write the session token file: %w", err)
		}
	}
	t.token, t.expires = resp.JSON201.Token, resp.JSON201.ExpiresAt
	return nil
}

// writePrivate replaces path's content, readable by the current user only, atomically: a session reading it gets
// the old token or the new one.
func writePrivate(path, content string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".token-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// NormalizeRemote turns a git remote URL into the hub's repo form, host/path (github.com/acme/web-app), the only way
// a repo leaves this machine (ADR-0013). Local paths and file URLs aren't repos the hub can know: ok is false.
func NormalizeRemote(remote string) (repo string, ok bool) {
	remote = strings.TrimSpace(remote)
	var host, path string
	switch {
	case strings.Contains(remote, "://"):
		u, err := url.Parse(remote)
		if err != nil || u.Host == "" {
			return "", false
		}
		switch u.Scheme {
		case "https", "http":
			host = u.Host
			if p := u.Port(); p == "443" || p == "80" {
				host = u.Hostname()
			}
		case "ssh", "git", "git+ssh":
			host = u.Hostname() // the ssh port says nothing about the repo
		default:
			return "", false // file:// and the like
		}
		path = u.Path
	case strings.HasPrefix(remote, "/") || strings.HasPrefix(remote, ".") || strings.HasPrefix(remote, "~"):
		return "", false
	default: // scp-like: [user@]host:path
		at, colon := strings.Index(remote, "@"), strings.Index(remote, ":")
		if colon < 0 || (at >= 0 && at > colon) {
			return "", false
		}
		host, path = remote[at+1:colon], remote[colon+1:]
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	if host == "" || path == "" || !strings.Contains(host, ".") || strings.Contains(path, "..") {
		return "", false
	}
	return strings.ToLower(host) + "/" + path, true
}
