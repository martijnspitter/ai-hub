package client

import (
	"context"
	"net/http"
)

// Hand-written helpers next to the generated client (client.gen.go). The CLI, and daemon use
// these instead of touching net/http themselves (ADR-0016).

// Credentials identify the caller and record provenance on every request. The token alone decides who the
// requests act as (ADR-0027): a person token acts as the person, an agent token as their personal agent.
type Credentials struct {
	Token   string // API token (hubt_…)
	Harness string // e.g. "claude-code"
	Label   string // short session label
	Repo    string // the repo the session works in, a normalised remote (github.com/acme/web-app)

	// TokenSource, when set, gives the token for each request instead of Token: a runner's short-lived agent
	// tokens change while it runs (#11). Its error fails the request.
	TokenSource func(ctx context.Context) (string, error)
}

// WithCredentials adds Authorization and the Hub-* provenance headers to every request.
func WithCredentials(c Credentials) ClientOption {
	return WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		token := c.Token
		if c.TokenSource != nil {
			var err error
			if token, err = c.TokenSource(ctx); err != nil {
				return err
			}
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if c.Harness != "" {
			req.Header.Set("Hub-Harness", c.Harness)
		}
		if c.Label != "" {
			req.Header.Set("Hub-Session-Label", c.Label)
		}
		if c.Repo != "" {
			req.Header.Set("Hub-Repo", c.Repo)
		}
		return nil
	})
}

// Problem categories, so callers can branch without importing net/http.
const (
	StatusOK                 = http.StatusOK
	StatusNoContent          = http.StatusNoContent
	StatusUnauthorized       = http.StatusUnauthorized
	StatusForbidden          = http.StatusForbidden
	StatusNotFound           = http.StatusNotFound
	StatusConflict           = http.StatusConflict
	StatusPreconditionFailed = http.StatusPreconditionFailed
)

// Version headers (packages/api/openapi.yaml, info.description): clients send the API version they were built against, the
// hub refuses an incompatible one (409 client_incompatible) and reports its own versions on every response.
const (
	ClientVersionHeader = "Hub-Client-Version"
	APIVersionHeader    = "Hub-API-Version"
	VersionHeader       = "Hub-Version"
)

// ClientVersion identifies a client to the hub.
type ClientVersion struct {
	APIVersion string // the API version (info.version) the client was built against: Hub-Client-Version
	UserAgent  string // the client's name and version, e.g. "hub-cli/v0.2.0"
}

// HubVersions are the versions a hub reports on every response.
type HubVersions struct {
	APIVersion string // Hub-API-Version
	Version    string // Hub-Version: the hub binary's version
}

// WithClientVersion sends v on every request, and passes the versions the hub reports on each response to observe
// (when not nil). Apply it after WithHTTPClient, if both are used.
func WithClientVersion(v ClientVersion, observe func(HubVersions)) ClientOption {
	return func(c *Client) error {
		next := c.Client
		if next == nil {
			next = &http.Client{}
		}
		c.Client = versionDoer{next: next, version: v, observe: observe}
		return nil
	}
}

type versionDoer struct {
	next    HttpRequestDoer
	version ClientVersion
	observe func(HubVersions)
}

func (d versionDoer) Do(req *http.Request) (*http.Response, error) {
	req.Header.Set(ClientVersionHeader, d.version.APIVersion)
	if d.version.UserAgent != "" {
		req.Header.Set("User-Agent", d.version.UserAgent)
	}
	resp, err := d.next.Do(req)
	if err == nil && d.observe != nil && resp.Header.Get(APIVersionHeader) != "" {
		d.observe(HubVersions{APIVersion: resp.Header.Get(APIVersionHeader), Version: resp.Header.Get(VersionHeader)})
	}
	return resp, err
}
