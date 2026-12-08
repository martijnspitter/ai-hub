// Package selfupdatetest is a fake GitHub releases server for tests of `hub update`: it keeps tests off the network and
// lets them pick what a release holds.
package selfupdatetest

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/selfupdate"
)

// Releases serves one release of acme/hub whose hub binary (linux/arm64) is "NEW BINARY".
type Releases struct {
	URL  string       // the base URL of both the releases API and the downloads
	Hits atomic.Int32 // calls to the releases API
}

// Source points a selfupdate.Source at the fake.
func (r *Releases) Source(userAgent string) selfupdate.Source {
	return selfupdate.Source{APIBase: r.URL, DownloadBase: r.URL, Repo: "acme/hub", UserAgent: userAgent}
}

// New starts the fake. checksums replaces the release's checksums.txt when not nil; block, when not nil, holds the
// releases API's answer until it is closed.
func New(t *testing.T, tag string, checksums *string, block <-chan struct{}) *Releases {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	_ = tw.WriteHeader(&tar.Header{Name: "hub", Mode: 0o755, Size: int64(len("NEW BINARY")), Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte("NEW BINARY"))
	_ = tw.Close()
	_ = zw.Close()
	sum := sha256.Sum256(buf.Bytes())
	sums := hex.EncodeToString(sum[:]) + "  hub_linux_arm64.tar.gz\n"
	if checksums != nil {
		sums = *checksums
	}
	r := &Releases{}
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/acme/hub/releases/latest", func(w http.ResponseWriter, req *http.Request) {
		r.Hits.Add(1)
		if block != nil {
			select {
			case <-block:
			case <-req.Context().Done():
			}
		}
		_, _ = w.Write([]byte(`{"tag_name":"` + tag + `","draft":false,"prerelease":false}`))
	})
	base := "/acme/hub/releases/download/" + tag + "/"
	mux.HandleFunc(base+"checksums.txt", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(sums)) })
	mux.HandleFunc(base+"hub_linux_arm64.tar.gz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(buf.Bytes()) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	r.URL = srv.URL
	return r
}
