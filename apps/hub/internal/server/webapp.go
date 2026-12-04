package server

import (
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
		if info, err := fs.Stat(assets, name); name == "" || err != nil || info.IsDir() {
			name = "index.html"
		}
		if path.Ext(name) == ".webmanifest" {
			// Not in Go's built-in table, and the OS mime database differs per host: without this it is text/plain.
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		http.ServeFileFS(w, r, assets, name)
	})
}
