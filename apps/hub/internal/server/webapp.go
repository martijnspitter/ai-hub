package server

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/problem"
)

// webNotBuilt is served at / by a hub built without the web app (see package web).
const webNotBuilt = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>AI Hub</title></head>
<body><h1>AI Hub</h1>
<p>This hub was built without its web app. Build it in with <code>make build</code>, or run <code>make dev-web</code>
for a development server that talks to this hub.</p></body></html>
`

// webApp serves the built web app at / (ADR-0014): its files as they are, and index.html for any other path so the
// client-side router can resolve it. The API lives under /v1, which the mux routes elsewhere.
func webApp(assets fs.FS, built bool) http.Handler {
	etags := fileETags(assets, built)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			problem.Write(w, httpserver.RequestID(r.Context()), problem.New(http.StatusMethodNotAllowed, "method_not_allowed",
				r.Method+" is not allowed here.", "The web app is read with GET; the API is under /v1."))
			return
		}
		if !built {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(webNotBuilt))
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		info, err := fs.Stat(assets, name)
		missing := name == "" || err != nil || info.IsDir()
		if missing && strings.HasPrefix(name, "assets/") {
			// A hashed asset from a build this binary no longer has (a tab open across an upgrade): index.html
			// served as JavaScript breaks the page, and a 404 lets the client notice and reload.
			w.Header().Set("Cache-Control", "no-store")
			http.NotFound(w, r)
			return
		}
		if missing {
			name = "index.html"
		}
		h := w.Header()
		switch {
		case strings.HasPrefix(name, "assets/"):
			h.Set("Cache-Control", "public, max-age=31536000, immutable") // the file name carries a content hash
		case name == "index.html" || name == "push-sw.js":
			h.Set("Cache-Control", "no-cache") // always revalidate so an upgrade reaches the browser
		default:
			h.Set("Cache-Control", "public, max-age=86400")
		}
		if etag, ok := etags[name]; ok {
			h.Set("ETag", etag)
		}
		if path.Ext(name) == ".webmanifest" {
			// Not in Go's built-in table, and the OS mime database differs per host: without this it is text/plain.
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		http.ServeFileFS(w, r, assets, name)
	})
}

// fileETags hashes the web app's files once at start: embedded files carry no modification time, so without an ETag a
// reload could not revalidate cheaply.
func fileETags(assets fs.FS, built bool) map[string]string {
	etags := map[string]string{}
	if !built {
		return etags
	}
	_ = fs.WalkDir(assets, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil //nolint:nilerr // best effort: a file without an ETag is still served
		}
		if data, err := fs.ReadFile(assets, p); err == nil {
			sum := sha256.Sum256(data)
			etags[p] = `"` + hex.EncodeToString(sum[:16]) + `"`
		}
		return nil
	})
	return etags
}
