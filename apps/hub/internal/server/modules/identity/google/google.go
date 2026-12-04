// Package google is the Google login provider (ADR-0011): OpenID Connect sign-in for the web app (authorization
// code + PKCE, state and nonce) and the OAuth device flow for the CLI, brokered by the hub so Google's client
// secrets never leave it. ID tokens are verified against Google's discovery document and JWKS (go-oidc).
package google

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Issuer is Google's OpenID Connect issuer.
const Issuer = "https://accounts.google.com"

// scopes are all the hub asks for: who the person is and their email.
var scopes = []string{oidc.ScopeOpenID, "email", "profile"}

// Config holds the two Google OAuth clients: a "Web application" client for the web app and a "TVs and Limited
// Input devices" client for the CLI's device flow.
type Config struct {
	ClientID           string
	ClientSecret       string
	DeviceClientID     string
	DeviceClientSecret string
	// Issuer overrides Google's issuer (tests run a fake Google). Empty means Issuer.
	Issuer string
	// HTTPClient talks to Google; nil means http.DefaultClient with a timeout.
	HTTPClient *http.Client
}

// Provider signs people in with Google. It implements app.LoginProvider and app.DeviceLoginProvider.
type Provider struct {
	cfg    Config
	client *http.Client
	logger *slog.Logger

	mu        sync.Mutex
	discovery *oidc.Provider // fetched on first use, so the hub starts even when Google is unreachable
}

var (
	_ app.LoginProvider       = (*Provider)(nil)
	_ app.DeviceLoginProvider = (*Provider)(nil)
)

// New creates the provider. Failures that look like an attack or a misconfiguration are logged to logger with
// their cause; callers get a generic sign-in error.
func New(cfg Config, logger *slog.Logger) *Provider {
	if cfg.Issuer == "" {
		cfg.Issuer = Issuer
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Provider{cfg: cfg, client: client, logger: logger}
}

// ID implements app.LoginProvider.
func (p *Provider) ID() string { return domain.ProviderGoogle }

var errSignInFailed = kernel.Unauthenticated("google_sign_in_failed", "Google did not confirm the sign-in",
	"Start signing in again. If it keeps failing, ask the hub's admin to check its Google client configuration.")

// failed logs why a sign-in failed and returns the error callers see.
func (p *Provider) failed(ctx context.Context, msg string, err error) error {
	p.logger.WarnContext(ctx, "google sign-in failed: "+msg, "error", err)
	return errSignInFailed
}

func (p *Provider) clientContext(ctx context.Context) context.Context {
	return oidc.ClientContext(ctx, p.client)
}

// provider returns Google's discovered configuration, fetching it on first use (and again after a failure).
func (p *Provider) provider(ctx context.Context) (*oidc.Provider, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.discovery != nil {
		return p.discovery, nil
	}
	// The key set keeps the discovery context: don't let the request that happened to come first cancel it.
	d, err := oidc.NewProvider(p.clientContext(context.WithoutCancel(ctx)), p.cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("google: discover %s: %w", p.cfg.Issuer, err)
	}
	p.discovery = d
	return d, nil
}

func (p *Provider) webConfig(d *oidc.Provider, redirectURI string) *oauth2.Config {
	return &oauth2.Config{
		ClientID: p.cfg.ClientID, ClientSecret: p.cfg.ClientSecret, Endpoint: d.Endpoint(), RedirectURL: redirectURI, Scopes: scopes,
	}
}

// AuthURL implements app.LoginProvider.
func (p *Provider) AuthURL(ctx context.Context, redirectURI, state, nonce, codeVerifier string) (string, error) {
	d, err := p.provider(ctx)
	if err != nil {
		return "", err
	}
	return p.webConfig(d, redirectURI).AuthCodeURL(state,
		oidc.Nonce(nonce), oauth2.S256ChallengeOption(codeVerifier),
		// People often have more than one Google account: let them pick the one for this hub.
		oauth2.SetAuthURLParam("prompt", "select_account"),
	), nil
}

// Exchange implements app.LoginProvider.
func (p *Provider) Exchange(ctx context.Context, redirectURI, code, codeVerifier, nonce string) (domain.ProviderIdentity, error) {
	if code == "" {
		return domain.ProviderIdentity{}, p.failed(ctx, "no authorization code", nil)
	}
	d, err := p.provider(ctx)
	if err != nil {
		return domain.ProviderIdentity{}, err
	}
	token, err := p.webConfig(d, redirectURI).Exchange(p.clientContext(ctx), code, oauth2.VerifierOption(codeVerifier))
	if err != nil {
		return domain.ProviderIdentity{}, p.failed(ctx, "exchange the authorization code", err)
	}
	raw, _ := token.Extra("id_token").(string)
	idToken, err := p.verify(ctx, d, p.cfg.ClientID, raw)
	if err != nil {
		return domain.ProviderIdentity{}, err
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce)) != 1 {
		return domain.ProviderIdentity{}, p.failed(ctx, "ID token nonce mismatch", nil)
	}
	return p.identity(ctx, idToken)
}

func (p *Provider) verify(ctx context.Context, d *oidc.Provider, clientID, raw string) (*oidc.IDToken, error) {
	if raw == "" {
		return nil, p.failed(ctx, "token response without an ID token", nil)
	}
	// Checks the signature against Google's JWKS (cached by the discovered provider), issuer, audience and expiry.
	idToken, err := d.Verifier(&oidc.Config{ClientID: clientID}).Verify(ctx, raw)
	if err != nil {
		return nil, p.failed(ctx, "verify the ID token", err)
	}
	return idToken, nil
}

// claims are the ID token claims the hub uses (https://developers.google.com/identity/openid-connect/openid-connect#an-id-tokens-payload).
type claims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	HostedDomain  string `json:"hd"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func (p *Provider) identity(ctx context.Context, idToken *oidc.IDToken) (domain.ProviderIdentity, error) {
	var c claims
	if err := idToken.Claims(&c); err != nil {
		return domain.ProviderIdentity{}, p.failed(ctx, "read the ID token's claims", err)
	}
	if idToken.Subject == "" || c.Email == "" {
		return domain.ProviderIdentity{}, p.failed(ctx, "ID token without subject or email", nil)
	}
	if !c.EmailVerified {
		return domain.ProviderIdentity{}, domain.ErrEmailNotVerified
	}
	return domain.ProviderIdentity{
		Provider: domain.ProviderGoogle, Subject: idToken.Subject, Email: c.Email, EmailVerified: true,
		HostedDomain: c.HostedDomain, DisplayName: c.Name, AvatarURL: c.Picture,
	}, nil
}

func (p *Provider) deviceConfig(d *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{ClientID: p.cfg.DeviceClientID, ClientSecret: p.cfg.DeviceClientSecret, Endpoint: d.Endpoint(), Scopes: scopes}
}

// StartDevice implements app.DeviceLoginProvider.
func (p *Provider) StartDevice(ctx context.Context) (app.DeviceAuthorization, error) {
	d, err := p.provider(ctx)
	if err != nil {
		return app.DeviceAuthorization{}, err
	}
	da, err := p.deviceConfig(d).DeviceAuth(p.clientContext(ctx))
	if err != nil {
		return app.DeviceAuthorization{}, fmt.Errorf("google: start device authorization: %w", err)
	}
	out := app.DeviceAuthorization{
		DeviceCode: da.DeviceCode, UserCode: da.UserCode, VerificationURL: da.VerificationURI,
		Interval: time.Duration(da.Interval) * time.Second,
	}
	if !da.Expiry.IsZero() {
		out.ExpiresIn = time.Until(da.Expiry)
	}
	return out, nil
}

// deviceTokenResponse is the token endpoint's answer to a device-code poll (RFC 8628 section 3.5).
type deviceTokenResponse struct {
	IDToken string `json:"id_token"`
	Error   string `json:"error"`
}

// PollDevice implements app.DeviceLoginProvider: one token request (x/oauth2's DeviceAccessToken would block and
// poll itself; the hub answers each of the CLI's polls with one request instead).
func (p *Provider) PollDevice(ctx context.Context, deviceCode string) (domain.ProviderIdentity, error) {
	d, err := p.provider(ctx)
	if err != nil {
		return domain.ProviderIdentity{}, err
	}
	form := url.Values{
		"client_id":     {p.cfg.DeviceClientID},
		"client_secret": {p.cfg.DeviceClientSecret},
		"device_code":   {deviceCode},
		"grant_type":    {"urn:ietf:params:oauth:grant-type:device_code"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.Endpoint().TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return domain.ProviderIdentity{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return domain.ProviderIdentity{}, fmt.Errorf("google: poll device token: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return domain.ProviderIdentity{}, fmt.Errorf("google: poll device token: %w", err)
	}
	var tr deviceTokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return domain.ProviderIdentity{}, fmt.Errorf("google: poll device token: %s: %w", resp.Status, err)
	}
	switch tr.Error {
	case "":
	case "authorization_pending":
		return domain.ProviderIdentity{}, app.ErrDevicePending
	case "slow_down":
		return domain.ProviderIdentity{}, app.ErrDeviceSlowDown
	case "access_denied":
		return domain.ProviderIdentity{}, app.ErrDeviceLoginDenied
	case "expired_token":
		return domain.ProviderIdentity{}, app.ErrDeviceLoginExpired
	default:
		return domain.ProviderIdentity{}, fmt.Errorf("google: poll device token: %s: %w", resp.Status, errors.New(tr.Error))
	}
	if resp.StatusCode != http.StatusOK {
		return domain.ProviderIdentity{}, fmt.Errorf("google: poll device token: unexpected %s", resp.Status)
	}
	idToken, err := p.verify(ctx, d, p.cfg.DeviceClientID, tr.IDToken)
	if err != nil {
		return domain.ProviderIdentity{}, err
	}
	return p.identity(ctx, idToken)
}
