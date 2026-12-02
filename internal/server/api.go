package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"

	apispec "github.com/martijnspitter/ai-hub/api"
	"github.com/martijnspitter/ai-hub/internal/api"
	askshttp "github.com/martijnspitter/ai-hub/internal/modules/asks/httpapi"
	identityapp "github.com/martijnspitter/ai-hub/internal/modules/identity/app"
	identityhttp "github.com/martijnspitter/ai-hub/internal/modules/identity/httpapi"
	inboxhttp "github.com/martijnspitter/ai-hub/internal/modules/inbox/httpapi"
	messaginghttp "github.com/martijnspitter/ai-hub/internal/modules/messaging/httpapi"
	sessionshttp "github.com/martijnspitter/ai-hub/internal/modules/sessions/httpapi"
	"github.com/martijnspitter/ai-hub/internal/platform/auth"
	"github.com/martijnspitter/ai-hub/internal/platform/buildinfo"
	"github.com/martijnspitter/ai-hub/internal/platform/httpserver"
	"github.com/martijnspitter/ai-hub/internal/platform/problem"
)

// apiHandlers implements the generated StrictServerInterface by embedding one handler set per module.
type apiHandlers struct {
	*systemHandlers
	*identityhttp.Identity
	*messaginghttp.Messaging
	*eventHandlers
	*inboxhttp.Inbox
	*adminHandlers
	*askshttp.Asks
	*sessionshttp.Sessions
}

var _ api.StrictServerInterface = apiHandlers{}

// mountAPI serves the spec-first API under /v1 (ADR-0016).
func mountAPI(h *httpserver.Server, logger *slog.Logger, handlers api.StrictServerInterface, identity *identityapp.Service, rules operationRules) {
	writeErr := func(w http.ResponseWriter, r *http.Request, err error) {
		p := problem.FromError(err)
		if p.Status >= http.StatusInternalServerError {
			logger.ErrorContext(r.Context(), "api request failed", "error", err, "request_id", httpserver.RequestID(r.Context()))
		}
		problem.Write(w, httpserver.RequestID(r.Context()), p)
	}
	strict := api.NewStrictHandlerWithOptions(handlers, []api.StrictMiddlewareFunc{requireAuth(rules)}, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			problem.Write(w, httpserver.RequestID(r.Context()),
				problem.New(http.StatusBadRequest, "invalid_request", err.Error(), "Check the request against GET /v1/openapi.json."))
		},
		ResponseErrorHandlerFunc: writeErr,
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
	h.Handle("/v1/", identityhttp.Authenticate(identity, writeErr)(mux))
}

// requireAuth rejects unauthenticated calls to every operation the spec doesn't mark public (`security: []`), and
// agent tokens on every operation it marks owner-only (`x-person-only: true`, ADR-0027), so security is declared in
// the contract, not scattered over handlers.
func requireAuth(rules operationRules) api.StrictMiddlewareFunc {
	return func(next api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
		if rules.public[operationID] {
			return next
		}
		require := auth.Require
		if rules.personOnly[operationID] {
			require = auth.RequirePerson
		}
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
			if _, err := require(ctx); err != nil {
				return nil, err
			}
			return next(ctx, w, r, req)
		}
	}
}

// operationRules is what the spec declares about each operation's credentials, by generated operation name.
type operationRules struct {
	public     map[string]bool // `security: []`: no credentials needed
	personOnly map[string]bool // `x-person-only: true`: owner-only, refuses agent tokens (ADR-0027)
}

// operationRulesOf reads the operation rules from the spec.
func operationRulesOf(doc map[string]any) operationRules {
	rules := operationRules{public: map[string]bool{}, personOnly: map[string]bool{}}
	paths, _ := doc["paths"].(map[string]any)
	for _, item := range paths {
		ops, _ := item.(map[string]any)
		for _, raw := range ops {
			op, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			id, _ := op["operationId"].(string)
			if id == "" {
				continue
			}
			if sec, declared := op["security"].([]any); declared && len(sec) == 0 {
				rules.public[goOperationName(id)] = true
			}
			if personOnly, _ := op["x-person-only"].(bool); personOnly {
				rules.personOnly[goOperationName(id)] = true
			}
		}
	}
	return rules
}

// goOperationName maps an operationId (get_server_info) to the generated name (GetServerInfo).
func goOperationName(id string) string {
	parts := strings.Split(id, "_")
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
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
