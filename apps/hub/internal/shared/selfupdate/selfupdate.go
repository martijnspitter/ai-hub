// Package selfupdate finds the latest release of AI Hub and installs it over the running hub binary (ADR-0032).
//
// Binaries come only from GitHub releases of this repository over HTTPS, and the SHA-256 of the archive must match the
// line for it in the same release's checksums.txt (as deploy/install.sh does). The update is written next to the
// binary and renamed over it, so a hub that is running keeps working and nothing is ever half-written. The places the
// files come from are fields of Source that only code (tests) can set: there is no flag or environment variable for them.
package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Repo is the GitHub repository releases come from.
const Repo = "martijnspitter/ai-hub"

const (
	maxMetadata = 1 << 20   // the releases API answer and checksums.txt
	maxArchive  = 256 << 20 // a release archive
	maxBinary   = 512 << 20 // the hub binary inside it
)

var tagPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// ValidTag reports whether tag is a release tag (vX.Y.Z). Tags come from the network and from flags and end up in URLs,
// so nothing else is ever used.
func ValidTag(tag string) bool { return tagPattern.MatchString(tag) }

// Source says where releases come from. The zero value of APIBase and DownloadBase means GitHub.
type Source struct {
	APIBase      string       // default https://api.github.com
	DownloadBase string       // default https://github.com
	Repo         string       // default Repo
	UserAgent    string       // sent on every request, e.g. hub/v0.1.0; nothing else identifies the caller
	HTTP         *http.Client // default: a client that never follows a redirect from https to http
}

func (s Source) client() *http.Client {
	if s.HTTP != nil {
		return s.HTTP
	}
	return &http.Client{CheckRedirect: refuseDowngrade}
}

func refuseDowngrade(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("too many redirects")
	}
	if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return errors.New("refusing a redirect from https to " + req.URL.Scheme)
	}
	return nil
}

func (s Source) repo() string {
	if s.Repo != "" {
		return s.Repo
	}
	return Repo
}

func orDefault(v, def string) string {
	if v != "" {
		return strings.TrimRight(v, "/")
	}
	return def
}

func (s Source) get(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", s.UserAgent)
	resp, err := s.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("GET %s: answer is larger than %d bytes", url, limit)
	}
	return body, nil
}

// Latest returns the tag of the latest release that is neither a draft nor a pre-release.
func (s Source) Latest(ctx context.Context) (string, error) {
	body, err := s.get(ctx, orDefault(s.APIBase, "https://api.github.com")+"/repos/"+s.repo()+"/releases/latest", maxMetadata)
	if err != nil {
		return "", err
	}
	var rel struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return "", fmt.Errorf("the releases answer isn't JSON: %w", err)
	}
	if rel.Draft || rel.Prerelease || !ValidTag(rel.Tag) {
		return "", errors.New("the latest release has no usable version tag")
	}
	return rel.Tag, nil
}

// AssetName is the archive `make dist` builds for a platform.
func AssetName(goos, goarch string) string { return "hub_" + goos + "_" + goarch + ".tar.gz" }

func (s Source) assetURL(tag, name string) string {
	return orDefault(s.DownloadBase, "https://github.com") + "/" + s.repo() + "/releases/download/" + tag + "/" + name
}

// Result says what Install did.
type Result struct {
	Version string `json:"version"`
	Asset   string `json:"asset"`
	SHA256  string `json:"sha256"`
	Path    string `json:"path"`
}

// Install downloads the release tag for goos/goarch, verifies it against the release's checksums.txt and replaces the
// binary at exe. It refuses a missing or mismatching checksum and leaves exe untouched on any failure.
func (s Source) Install(ctx context.Context, tag, goos, goarch, exe string) (Result, error) {
	if !ValidTag(tag) {
		return Result{}, fmt.Errorf("%q isn't a release version", tag)
	}
	asset := AssetName(goos, goarch)
	sums, err := s.get(ctx, s.assetURL(tag, "checksums.txt"), maxMetadata)
	if err != nil {
		return Result{}, fmt.Errorf("couldn't download checksums.txt of %s: %w", tag, err)
	}
	want, ok := checksumFor(string(sums), asset)
	if !ok {
		return Result{}, fmt.Errorf("checksums.txt of %s has no entry for %s", tag, asset)
	}
	archive, err := s.get(ctx, s.assetURL(tag, asset), maxArchive)
	if err != nil {
		return Result{}, fmt.Errorf("couldn't download %s: %w", asset, err)
	}
	sum := sha256.Sum256(archive)
	if got := hex.EncodeToString(sum[:]); got != want {
		return Result{}, fmt.Errorf("checksum mismatch for %s (got %s, want %s)", asset, got, want)
	}
	if err := replaceBinary(archive, exe); err != nil {
		return Result{}, err
	}
	return Result{Version: tag, Asset: asset, SHA256: want, Path: exe}, nil
}

// checksumFor finds asset in a `shasum -a 256` listing ("<hex>  <name>", or "<hex> *<name>").
func checksumFor(sums, asset string) (string, bool) {
	for _, line := range strings.Split(sums, "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && (f[1] == asset || f[1] == "*"+asset) && len(f[0]) == 64 {
			return strings.ToLower(f[0]), true
		}
	}
	return "", false
}

// replaceBinary extracts the hub binary from a .tar.gz into a temporary file next to exe and renames it over exe.
func replaceBinary(archive []byte, exe string) (err error) {
	zr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return fmt.Errorf("the archive isn't a .tar.gz: %w", err)
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return errors.New("the archive has no hub binary")
		}
		if err != nil {
			return fmt.Errorf("reading the archive: %w", err)
		}
		if h.Typeflag == tar.TypeReg && h.Name == "hub" {
			return writeAtomically(tr, exe)
		}
	}
}

func writeAtomically(r io.Reader, exe string) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(exe), ".hub.new-*")
	if err != nil {
		return fmt.Errorf("can't write next to %s: %w", exe, err)
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	n, err := io.Copy(tmp, io.LimitReader(r, maxBinary+1))
	if err != nil {
		return fmt.Errorf("extracting hub: %w", err)
	}
	if n == 0 || n > maxBinary {
		return errors.New("the hub binary in the archive has an unusable size")
	}
	if err = tmp.Chmod(0o755); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), exe); err != nil {
		return fmt.Errorf("replacing %s: %w", exe, err)
	}
	return nil
}

// cacheFile is what the daily check remembers.
type cacheFile struct {
	CheckedAt time.Time `json:"checked_at"`
	Latest    string    `json:"latest"`
}

const cacheName = "update-check.json"

func readCache(dir string) cacheFile {
	var c cacheFile
	if b, err := os.ReadFile(filepath.Join(dir, cacheName)); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	if !ValidTag(c.Latest) {
		c.Latest = ""
	}
	return c
}

func writeCache(dir string, c cacheFile) {
	b, err := json.Marshal(c)
	if err != nil || os.MkdirAll(dir, 0o700) != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".update-check-*")
	if err != nil {
		return
	}
	_, werr := tmp.Write(b)
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), filepath.Join(dir, cacheName)) != nil {
		_ = os.Remove(tmp.Name())
	}
}

// Cached returns the latest release the last check found, or "".
func Cached(dir string) string { return readCache(dir).Latest }

// Due reports whether the last check is more than a day old (or there was none).
func Due(dir string, now time.Time) bool {
	return now.Sub(readCache(dir).CheckedAt) >= 24*time.Hour
}

// Refresh asks for the latest release and remembers it in dir. The attempt is recorded first, so a slow or failing
// network is retried tomorrow, not on every command. Errors are not reported: a check never gets in the way.
func (s Source) Refresh(ctx context.Context, dir string, now time.Time) {
	c := readCache(dir)
	c.CheckedAt = now
	writeCache(dir, c)
	if tag, err := s.Latest(ctx); err == nil {
		c.Latest = tag
		writeCache(dir, c)
	}
}
