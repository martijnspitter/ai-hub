package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(t *testing.T, h http.Handler, method, target string) (int, string, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, http.NoBody))
	body, _ := io.ReadAll(rec.Body)
	return rec.Code, rec.Header().Get("Content-Type"), string(body)
}

func TestWebAppServesFilesAndFallsBackToIndexForRoutes(t *testing.T) {
	t.Parallel()
	assets := fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><title>app</title>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	h := webApp(assets, true)

	for _, target := range []string{"/", "/channels/dev", "/channels/dev/threads/msg_1", "/assets"} {
		if code, _, body := get(t, h, http.MethodGet, target); code != http.StatusOK || !strings.Contains(body, "<title>app</title>") {
			t.Fatalf("GET %s: %d %q", target, code, body)
		}
	}
	if code, ctype, body := get(t, h, http.MethodGet, "/assets/app.js"); code != http.StatusOK || body != "console.log(1)" ||
		!strings.HasPrefix(ctype, "text/javascript") {
		t.Fatalf("GET /assets/app.js: %d %q %q", code, ctype, body)
	}
	if code, ctype, _ := get(t, h, http.MethodPost, "/"); code != http.StatusMethodNotAllowed || ctype != "application/problem+json" {
		t.Fatalf("POST /: %d %q", code, ctype)
	}
}

func TestWebAppSaysWhenItIsNotBuiltIn(t *testing.T) {
	t.Parallel()
	code, ctype, body := get(t, webApp(nil, false), http.MethodGet, "/channels")
	if code != http.StatusNotFound || !strings.HasPrefix(ctype, "text/html") || !strings.Contains(body, "make build") {
		t.Fatalf("GET without the web app: %d %q %q", code, ctype, body)
	}
}

func TestWebAppServesTheIconSet(t *testing.T) {
	t.Parallel()
	assets := fstest.MapFS{
		"index.html":           {Data: []byte("<!doctype html>")},
		"favicon.svg":          {Data: []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>")},
		"favicon.ico":          {Data: []byte("ico")},
		"apple-touch-icon.png": {Data: []byte("png")},
		"site.webmanifest":     {Data: []byte(`{"name":"AI Hub"}`)},
	}
	h := webApp(assets, true)
	for target, prefix := range map[string]string{
		"/favicon.svg":          "image/svg+xml",
		"/favicon.ico":          "image/",
		"/apple-touch-icon.png": "image/png",
		"/site.webmanifest":     "application/manifest+json",
	} {
		code, ctype, body := get(t, h, http.MethodGet, target)
		if code != http.StatusOK || !strings.HasPrefix(ctype, prefix) || strings.Contains(body, "<!doctype") {
			t.Fatalf("GET %s: %d %q %q", target, code, ctype, body)
		}
	}
}

func header(t *testing.T, h http.Handler, target string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, http.NoBody)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func cachingApp() http.Handler {
	return webApp(fstest.MapFS{
		"index.html":           {Data: []byte("<!doctype html><title>app</title>")},
		"assets/app-abc123.js": {Data: []byte("console.log(1)")},
		"push-sw.js":           {Data: []byte("// sw")},
		"favicon.svg":          {Data: []byte("<svg/>")},
	}, true)
}

func TestWebAppCachesHashedAssetsForever(t *testing.T) {
	t.Parallel()
	rec := header(t, cachingApp(), "/assets/app-abc123.js", nil)
	if got := rec.Header().Get("Cache-Control"); rec.Code != http.StatusOK || got != "public, max-age=31536000, immutable" {
		t.Fatalf("hashed asset: %d %q", rec.Code, got)
	}
}

func TestWebAppAMissingAssetIs404NotIndex(t *testing.T) {
	t.Parallel()
	rec := header(t, cachingApp(), "/assets/gone-def456.js", nil)
	if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "<title>app</title>") {
		t.Fatalf("missing asset: %d %q", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); strings.Contains(cc, "immutable") {
		t.Fatalf("a 404 must not be cached as immutable: %q", cc)
	}
}

func TestWebAppRoutesGetIndexThatRevalidates(t *testing.T) {
	t.Parallel()
	h := cachingApp()
	rec := header(t, h, "/channels/dev", nil)
	etag := rec.Header().Get("ETag")
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-cache" || etag == "" {
		t.Fatalf("route: %d %q %q", rec.Code, rec.Header().Get("Cache-Control"), etag)
	}
	if rec := header(t, h, "/channels/dev", map[string]string{"If-None-Match": etag}); rec.Code != http.StatusNotModified {
		t.Fatalf("If-None-Match: %d", rec.Code)
	}
}

func TestWebAppServiceWorkerAlwaysRevalidates(t *testing.T) {
	t.Parallel()
	if got := header(t, cachingApp(), "/push-sw.js", nil).Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("push-sw.js: %q", got)
	}
}

func TestWebAppOtherStaticFilesGetAShortCache(t *testing.T) {
	t.Parallel()
	if got := header(t, cachingApp(), "/favicon.svg", nil).Header().Get("Cache-Control"); got != "public, max-age=86400" {
		t.Fatalf("favicon: %q", got)
	}
}
