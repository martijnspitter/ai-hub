package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	activityhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/activity/httpapi"
	artifactsdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/domain"
	artifactshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/httpapi"
	askshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/httpapi"
	connectionshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/httpapi"
	extensionshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/httpapi"
	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	identityhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/httpapi"
	inboxhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/httpapi"
	memoryhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/httpapi"
	messaginghttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/httpapi"
	onboardingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/app"
	onboardinghttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/onboarding/httpapi"
	overviewhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/httpapi"
	pushhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/httpapi"
	sessionshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/httpapi"
	swarmshttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/swarms/httpapi"
	workhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/work/httpapi"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/problem"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/setuphealth"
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
	*memoryhttp.Memory
	*extensionshttp.Extensions
	*onboardinghttp.Onboarding
	*pushhttp.Push
	*swarmshttp.Swarms
	*workhttp.Work
	*activityhttp.Activity
	*overviewhttp.Overview
	*connectionshttp.Connections
	*artifactshttp.Artifacts
}

var _ api.StrictServerInterface = apiHandlers{}

// mountAPI serves the spec-first API under /v1 (ADR-0016).
func mountAPI(h *httpserver.Server, logger *slog.Logger, handlers api.StrictServerInterface, identity *identityapp.Service, rules operationRules, info api.ServerInfo,
	limiter *agentRateLimiter, adapters []previousVersion, guard *sessionGuard,
) {
	writeErr := func(w http.ResponseWriter, r *http.Request, err error) {
		p := problem.FromError(err)
		if p.Status >= http.StatusInternalServerError {
			logger.ErrorContext(r.Context(), "api request failed", "error", err, "request_id", httpserver.RequestID(r.Context()))
		}
		problem.Write(w, httpserver.RequestID(r.Context()), p)
	}
	// The last middleware runs first: an incompatible client hears that before anything about its credentials.
	// Agent tokens' writes are rate limited once they have passed both (#95).
	middlewares := []api.StrictMiddlewareFunc{limitAgentWrites(limiter), requireAuth(rules, guard), requireCompatibleClient(info), annotateRequests()}
	strict := api.NewStrictHandlerWithOptions(handlers, middlewares, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				problem.Write(w, httpserver.RequestID(r.Context()), problem.New(http.StatusRequestEntityTooLarge, "body_too_large",
					fmt.Sprintf("The request is larger than the %d MiB this operation takes.", tooBig.Limit>>20),
					"A design is at most 1 MiB of UTF-8: shrink inline images, or drop what the design doesn't need."))
				return
			}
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
	h.Handle("/v1/", versionHeaders(info)(limitArtifactBodies(identityhttp.Authenticate(identity, writeErr)(adaptPreviousVersion(info, adapters)(mux)))))
}

// limitArtifactBodies caps the request of post_artifact (the one operation whose body is large): the content is at most 1 MiB of
// UTF-8, which JSON may escape to six times its size, so the request may take artifactsdomain.MaxRequestBytes. The operation's own
// limit is the content's size, counted after decoding; this one only keeps a request from filling memory first.
func limitArtifactBodies(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/v1/threads/") && strings.HasSuffix(r.URL.Path, "/artifacts") {
			r.Body = http.MaxBytesReader(w, r.Body, artifactsdomain.MaxRequestBytes)
		}
		next.ServeHTTP(w, r)
	})
}

// Version headers (packages/api/openapi.yaml, info.description): clients send the API version they were built against, and
// every /v1 response says which versions the hub runs.
const (
	clientVersionHeader = "Hub-Client-Version"
	apiVersionHeader    = "Hub-API-Version"
	hubVersionHeader    = "Hub-Version"
)

// versionHeaders stamps the hub's API and binary versions on every /v1 response, so clients notice when they're older.
func versionHeaders(info api.ServerInfo) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(apiVersionHeader, info.ApiVersion)
			w.Header().Set(hubVersionHeader, info.Version)
			next.ServeHTTP(w, r)
		})
	}
}

// requireCompatibleClient refuses a request whose Hub-Client-Version is incompatible with the hub's API version
// before the operation runs, so an old client can't write with outdated assumptions. Requests without the header
// aren't checked (curl, older clients), and get_server_info always answers: it's how a client learns what to install.
func requireCompatibleClient(info api.ServerInfo) api.StrictMiddlewareFunc {
	return func(next api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
		if operationID == "GetServerInfo" {
			return next
		}
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
			if sent := r.Header.Values(clientVersionHeader); len(sent) > 0 && !buildinfo.APICompatible(sent[0], info.ApiVersion) {
				return nil, errClientIncompatible(sent[0], info)
			}
			return next(ctx, w, r, req)
		}
	}
}

func errClientIncompatible(clientAPIVersion string, info api.ServerInfo) error {
	return kernel.Conflict("client_incompatible",
		fmt.Sprintf("this client speaks API %q and this hub API %s (hub %s): they aren't compatible", clientAPIVersion, info.ApiVersion, info.Version),
		"Install the hub CLI (or client) that matches this hub: hub "+info.Version+" (README: Join your team's hub). get_server_info shows the hub's versions.")
}

// requireAuth rejects unauthenticated calls to every operation the spec doesn't mark public (`security: []`), and
// agent tokens on every operation it marks owner-only (`x-person-only: true`, ADR-0027), everything but a runner's
// token on the ones it marks `x-runner-only: true`, and session tokens (ADR-0034) outside their scope, so security is
// declared in the contract, not scattered over handlers. Ordinary agent and person tokens pass the last two untouched.
func requireAuth(rules operationRules, guard *sessionGuard) api.StrictMiddlewareFunc {
	return func(next api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
		if rules.public[operationID] {
			return next
		}
		require := auth.Require
		if rules.personOnly[operationID] {
			require = auth.RequirePerson
		}
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
			a, err := require(ctx)
			if err != nil {
				return nil, err
			}
			if rules.runnerOnly[operationID] {
				if _, err := auth.RequireRunner(ctx); err != nil {
					return nil, err
				}
			}
			if a.Session != nil {
				if ctx, err = guard.enforce(ctx, a, operationID, rules.sessionScope[operationID], req); err != nil {
					return nil, err
				}
			}
			return next(ctx, w, r, req)
		}
	}
}

// operationRules is what the spec declares about each operation's credentials, by generated operation name.
type operationRules struct {
	public     map[string]bool // `security: []`: no credentials needed
	personOnly map[string]bool // `x-person-only: true`: owner-only, refuses agent tokens (ADR-0027)
	runnerOnly map[string]bool // `x-runner-only: true`: only a runner's token (ADR-0034)

	// sessionScope is `x-session-scope`: the narrowest scope of session token that may call the operation. An
	// operation that isn't in it is refused to session tokens.
	sessionScope map[string]auth.SessionScope
}

// operationRulesOf reads the operation rules from the spec.
func operationRulesOf(doc map[string]any) operationRules {
	rules := operationRules{public: map[string]bool{}, personOnly: map[string]bool{}, runnerOnly: map[string]bool{}, sessionScope: map[string]auth.SessionScope{}}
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
			if runnerOnly, _ := op["x-runner-only"].(bool); runnerOnly {
				rules.runnerOnly[goOperationName(id)] = true
			}
			if raw, _ := op["x-session-scope"].(string); raw != "" {
				if scope, ok := auth.ParseSessionScope(raw); ok {
					rules.sessionScope[goOperationName(id)] = scope
				}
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

// newSystemHandlers serves doc, the embedded spec (apispec.Document), which nothing else may change.
// hub is this hub's URL and release version (onboardingConfig): a release has an installer, any other build none.
func newSystemHandlers(instanceID string, dev bool, hub onboardingapp.Config, doc map[string]any) (*systemHandlers, error) {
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
			Build:      buildOf(hub.Version),
			// Empty for a dev build and for a release that doesn't know its public URL (setuphealth.InstallCommand).
			InstallCommand: setuphealth.InstallCommand(hub.HubURL, hub.Version),
		},
		spec: doc,
	}, nil
}

// buildOf is what the hub binary is: a release when it has a release version (onboardingConfig leaves it empty for a dev
// or untagged build), else a dev build. Not dev mode.
func buildOf(release string) api.ServerInfoBuild {
	if release != "" {
		return api.ServerBuildRelease
	}
	return api.ServerBuildDev
}

func (s *systemHandlers) GetServerInfo(context.Context, api.GetServerInfoRequestObject) (api.GetServerInfoResponseObject, error) {
	return api.GetServerInfo200JSONResponse(s.info), nil
}

func (s *systemHandlers) GetOpenapiSpec(context.Context, api.GetOpenapiSpecRequestObject) (api.GetOpenapiSpecResponseObject, error) {
	return api.GetOpenapiSpec200JSONResponse(s.spec), nil
}
