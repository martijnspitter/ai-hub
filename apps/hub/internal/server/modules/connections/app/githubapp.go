package app

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
)

// GitHubCredentials is what the hub needs to act as its GitHub App on one installation (ADR-0037 decision 9).
type GitHubCredentials struct {
	AppID          int64
	InstallationID int64
	PrivateKey     []byte // the App's private key, PEM
}

// InstallationToken is a short-lived token for one installation (read-only: the App holds read permissions only).
type InstallationToken struct {
	Token     string
	ExpiresAt time.Time
}

// GitHubAuth is how the hub authenticates to GitHub as its App: the seam the fetches of #424 use, and the tests fake.
type GitHubAuth interface {
	// Verify checks the credentials against GitHub: the App id, the key and the installation must fit together.
	Verify(ctx context.Context, c GitHubCredentials) error
	// InstallationToken exchanges the App's JWT for an installation token.
	InstallationToken(ctx context.Context, c GitHubCredentials) (InstallationToken, error)
	// Item fetches the state of one pull request or issue with an installation token (reconciliation, ADR-0037 decision 12): the
	// item as GitHub's API describes it, as the webhook event type it would have come in ("pull_request" or "issues"). kind is
	// "pull_request", "issue" or "either" (written owner/repo#12). found is false when the repo or item isn't there or the
	// installation can't see it.
	Item(ctx context.Context, t InstallationToken, repo string, number int64, kind string) (event string, item []byte, found bool, err error)
	// Checks fetches the check suites and the check runs of a commit (#424, Checks: read-only): GitHub's lists as it answers them,
	// the latest run of each check. found is false when the repo or commit isn't there or the installation can't read its checks.
	Checks(ctx context.Context, t InstallationToken, repo, sha string) (suites, runs []byte, found bool, err error)
}

// DefaultGitHubAPI is GitHub's API. A GitHub Enterprise Server hub would use its own base URL.
const DefaultGitHubAPI = "https://api.github.com"

// GitHubClient implements GitHubAuth with the standard library only: a JWT signed RS256, an installation token over HTTPS.
type GitHubClient struct {
	// BaseURL of the API; DefaultGitHubAPI when empty.
	BaseURL string
	// HTTP is the client to use; a client with a timeout that follows no redirects when nil.
	HTTP *http.Client
	// Now is the clock; time.Now when nil.
	Now func() time.Time
}

var _ GitHubAuth = (*GitHubClient)(nil)

const (
	maxGitHubResponse = 1 << 20
	jwtLifetime       = 9 * time.Minute // GitHub allows ten
	jwtBackdate       = time.Minute     // for clocks that run ahead of GitHub's
)

// ParsePrivateKey reads a GitHub App's private key (PEM, PKCS#1 as GitHub issues it, or PKCS#8).
func ParsePrivateKey(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("not a PEM block")
	}
	if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("not an RSA private key")
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not an RSA private key")
	}
	return rk, nil
}

// AppJWT signs the token that authenticates as the App itself (RS256, valid for nine minutes).
func AppJWT(appID int64, key *rsa.PrivateKey, now time.Time) (string, error) {
	enc := base64.RawURLEncoding.EncodeToString
	header := enc([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claims, err := json.Marshal(map[string]any{
		"iat": now.Add(-jwtBackdate).Unix(), "exp": now.Add(jwtLifetime).Unix(), "iss": strconv.FormatInt(appID, 10),
	})
	if err != nil {
		return "", err
	}
	signing := header + "." + enc(claims)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", fmt.Errorf("sign the App's token: %w", err)
	}
	return signing + "." + enc(sig), nil
}

func (c *GitHubClient) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *GitHubClient) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// InstallationToken implements GitHubAuth. Errors say what failed and never carry a key, a token or GitHub's body.
func (c *GitHubClient) InstallationToken(ctx context.Context, cr GitHubCredentials) (InstallationToken, error) {
	key, err := ParsePrivateKey(cr.PrivateKey)
	if err != nil {
		return InstallationToken{}, fmt.Errorf("the GitHub App's private key: %w", err)
	}
	jwt, err := AppJWT(cr.AppID, key, c.now())
	if err != nil {
		return InstallationToken{}, err
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = DefaultGitHubAPI
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/app/installations/%d/access_tokens", base, cr.InstallationID), nil)
	if err != nil {
		return InstallationToken{}, err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "ai-hub")
	resp, err := c.client().Do(req)
	if err != nil {
		return InstallationToken{}, errors.New("GitHub could not be reached")
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxGitHubResponse))
	if err != nil {
		return InstallationToken{}, errors.New("GitHub's answer could not be read")
	}
	if resp.StatusCode != http.StatusCreated {
		return InstallationToken{}, fmt.Errorf("GitHub answered %d to the installation token request", resp.StatusCode)
	}
	var out struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.Token == "" {
		return InstallationToken{}, errors.New("GitHub's answer holds no installation token")
	}
	return InstallationToken{Token: out.Token, ExpiresAt: out.ExpiresAt}, nil
}

// Verify implements GitHubAuth: getting an installation token proves that the App id, the key and the installation fit.
func (c *GitHubClient) Verify(ctx context.Context, cr GitHubCredentials) error {
	_, err := c.InstallationToken(ctx, cr)
	return err
}

// Item implements GitHubAuth: GET /repos/{repo}/pulls/{n} for a pull request, /issues/{n} for an issue; "either" asks for the
// pull request first and falls back to the issue. repo is checked to be owner/name before it goes into a URL.
func (c *GitHubClient) Item(ctx context.Context, t InstallationToken, repo string, number int64, kind string) (string, []byte, bool, error) {
	if !validRepo(repo) || number <= 0 {
		return "", nil, false, nil
	}
	if kind != "issue" {
		body, found, err := c.get(ctx, t, fmt.Sprintf("/repos/%s/pulls/%d", repo, number))
		if err != nil || found {
			return "pull_request", body, found, err
		}
	}
	if kind == "pull_request" {
		return "", nil, false, nil
	}
	body, found, err := c.get(ctx, t, fmt.Sprintf("/repos/%s/issues/%d", repo, number))
	return "issues", body, found, err
}

// Checks implements GitHubAuth: GET /repos/{repo}/commits/{sha}/check-suites and /check-runs (first 100 of each; a commit with
// more has its first). repo and sha are checked before they go into a URL.
func (c *GitHubClient) Checks(ctx context.Context, t InstallationToken, repo, sha string) ([]byte, []byte, bool, error) {
	if !validRepo(repo) || !domain.ValidSHA(sha) {
		return nil, nil, false, nil
	}
	suites, found, err := c.get(ctx, t, fmt.Sprintf("/repos/%s/commits/%s/check-suites?per_page=100", repo, sha))
	if err != nil || !found {
		return nil, nil, false, err
	}
	runs, found, err := c.get(ctx, t, fmt.Sprintf("/repos/%s/commits/%s/check-runs?per_page=100", repo, sha))
	if err != nil || !found {
		return nil, nil, false, err
	}
	return suites, runs, true, nil
}

func validRepo(repo string) bool {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return false
	}
	for _, part := range []string{owner, name} {
		if strings.ContainsFunc(part, func(r rune) bool { return !repoChar(r) }) {
			return false
		}
	}
	return owner != "." && owner != ".." && name != "." && name != ".."
}

func repoChar(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.'
}

// get reads one path of the API with an installation token: found is false for a 404 (or a 403 the installation can't read).
func (c *GitHubClient) get(ctx context.Context, t InstallationToken, path string) ([]byte, bool, error) {
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = DefaultGitHubAPI
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Authorization", "Bearer "+t.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "ai-hub")
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, false, errors.New("GitHub could not be reached")
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxGitHubResponse))
	if err != nil {
		return nil, false, errors.New("GitHub's answer could not be read")
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return body, true, nil
	case http.StatusNotFound, http.StatusForbidden, http.StatusGone:
		return nil, false, nil
	default:
		return nil, false, fmt.Errorf("GitHub answered %d to a read", resp.StatusCode)
	}
}
