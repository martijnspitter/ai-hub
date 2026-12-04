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
	code, ctype, body := get(t, webApp(nil, false), http.MethodGet, "/channels")
	if code != http.StatusNotFound || !strings.HasPrefix(ctype, "text/html") || !strings.Contains(body, "make build") {
		t.Fatalf("GET without the web app: %d %q %q", code, ctype, body)
	}
}

func TestWebAppServesTheIconSet(t *testing.T) {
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
