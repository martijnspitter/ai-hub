package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	apispec "github.com/martijnspitter/ai-hub/api"
	"github.com/martijnspitter/ai-hub/internal/api"
	"github.com/martijnspitter/ai-hub/internal/platform/buildinfo"
	"github.com/martijnspitter/ai-hub/internal/platform/httpserver"
	"github.com/martijnspitter/ai-hub/internal/platform/problem"
)

// apiHandlers implements the generated StrictServerInterface by embedding one handler set per module.
type apiHandlers struct {
	*systemHandlers
}

var _ api.StrictServerInterface = apiHandlers{}

// mountAPI serves the spec-first API under /v1 (ADR-0016).
func mountAPI(h *httpserver.Server, logger *slog.Logger, handlers api.StrictServerInterface) {
	strict := api.NewStrictHandlerWithOptions(handlers, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			problem.Write(w, httpserver.RequestID(r.Context()),
				problem.New(http.StatusBadRequest, "invalid_request", err.Error(), "Check the request against GET /v1/openapi.json."))
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			p := problem.FromError(err)
			if p.Status >= http.StatusInternalServerError {
				logger.ErrorContext(r.Context(), "api handler failed", "error", err, "request_id", httpserver.RequestID(r.Context()))
			}
			problem.Write(w, httpserver.RequestID(r.Context()), p)
		},
	})

	mux := http.NewServeMux()
	api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		BaseURL:    "/v1",
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			problem.Write(w, httpserver.RequestID(r.Context()),
				problem.New(http.StatusBadRequest, "invalid_request", err.Error(), "Check the parameters against GET /v1/openapi.json."))
		},
	})
	mux.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) {
		problem.Write(w, httpserver.RequestID(r.Context()), problem.New(http.StatusNotFound, "not_found",
			fmt.Sprintf("No operation for %s %s.", r.Method, r.URL.Path), "See GET /v1/openapi.json for the available operations."))
	})
	h.Handle("/v1/", mux)
}

// systemHandlers serves information about the hub itself.
type systemHandlers struct {
	info api.ServerInfo
	spec map[string]any
}

func newSystemHandlers(instanceID string, dev bool) (*systemHandlers, error) {
	doc, err := apispec.Document()
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(instanceID)
	if err != nil {
		return nil, fmt.Errorf("instance id: %w", err)
	}
	return &systemHandlers{
		info: api.ServerInfo{
			Version:    buildinfo.Get().Version,
			ApiVersion: apispec.Version(doc),
			InstanceId: id,
			Dev:        dev,
		},
		spec: doc,
	}, nil
}

func (s *systemHandlers) GetServerInfo(context.Context, api.GetServerInfoRequestObject) (api.GetServerInfoResponseObject, error) {
	return api.GetServerInfo200JSONResponse(s.info), nil
}

func (s *systemHandlers) GetOpenapiSpec(context.Context, api.GetOpenapiSpecRequestObject) (api.GetOpenapiSpecResponseObject, error) {
	return api.GetOpenapiSpec200JSONResponse(s.spec), nil
}
