package server

import (
	"bytes"
	"io"
	"net/http"
	"strconv"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/problem"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
)

// previousVersion is how the hub keeps serving the previous API version after a breaking change (ADR-0032 point 3).
// It's a thin adapter at the HTTP edge: handlers, app services and the domain only know the current shape. The adapter
// turns the old client's request body into the current shape and the current answer back into the old one, for the
// requests it matches, and only for clients whose Hub-Client-Version is behind the hub's (buildinfo.APIBehind).
// An adapter is added in the PR that makes the breaking change and removed when the window moves past it
// (packages/api/AGENTS.md, "Making a breaking change"). The hub has none while no breaking change has happened.
type previousVersion struct {
	// Matches says which requests the adapter reshapes (the full request path, /v1 included).
	Matches func(method, path string) bool
	// Request turns the previous version's JSON body into the current one. Nil: bodies are unchanged.
	Request func(body []byte) ([]byte, error)
	// Response turns the current version's answer into the previous one. Nil: answers are unchanged. It sees every
	// status, problems included.
	Response func(status int, body []byte) []byte
}

// previousVersionAdapters are the adapters of the current compatibility window: none yet.
func previousVersionAdapters() []previousVersion { return nil }

// adaptPreviousVersion applies the adapters to requests from clients that speak the previous API version. Anything
// else (current clients, no header, other requests) passes through untouched, so streams like GET /v1/events are
// never buffered unless an adapter asks for it.
func adaptPreviousVersion(info api.ServerInfo, adapters []previousVersion) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if len(adapters) == 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sent := r.Header.Values(clientVersionHeader)
			if len(sent) == 0 || !buildinfo.APIBehind(sent[0], info.ApiVersion) {
				next.ServeHTTP(w, r)
				return
			}
			var matched []previousVersion
			for _, a := range adapters {
				if a.Matches(r.Method, r.URL.Path) {
					matched = append(matched, a)
				}
			}
			if len(matched) == 0 {
				next.ServeHTTP(w, r)
				return
			}
			if r.Body != nil && r.Body != http.NoBody {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					problem.Write(w, httpserver.RequestID(r.Context()),
						problem.New(http.StatusBadRequest, "invalid_request", err.Error(), "Check the request against GET /v1/openapi.json."))
					return
				}
				for _, a := range matched {
					if a.Request == nil {
						continue
					}
					if body, err = a.Request(body); err != nil {
						problem.Write(w, httpserver.RequestID(r.Context()),
							problem.New(http.StatusBadRequest, "invalid_request", err.Error(), "Check the request against GET /v1/openapi.json."))
						return
					}
				}
				r.Body = io.NopCloser(bytes.NewReader(body))
				r.ContentLength = int64(len(body))
				r.Header.Set("Content-Length", strconv.Itoa(len(body)))
			}
			rec := &bufferedResponse{header: http.Header{}, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			out := rec.body.Bytes()
			for i := len(matched) - 1; i >= 0; i-- {
				if matched[i].Response != nil {
					out = matched[i].Response(rec.status, out)
				}
			}
			for k, v := range rec.header {
				w.Header()[k] = v
			}
			w.Header().Set("Content-Length", strconv.Itoa(len(out)))
			w.WriteHeader(rec.status)
			_, _ = w.Write(out)
		})
	}
}

// bufferedResponse holds an answer so an adapter can reshape it before it is sent.
type bufferedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (b *bufferedResponse) Header() http.Header         { return b.header }
func (b *bufferedResponse) WriteHeader(status int)      { b.status = status }
func (b *bufferedResponse) Write(p []byte) (int, error) { return b.body.Write(p) }
