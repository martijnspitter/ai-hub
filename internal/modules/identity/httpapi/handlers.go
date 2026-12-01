// Package httpapi implements the identity operations of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"net/http"
	"strings"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/internal/api"
	"github.com/martijnspitter/ai-hub/internal/modules/identity/app"
	"github.com/martijnspitter/ai-hub/internal/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/internal/modules/identity/store"
	"github.com/martijnspitter/ai-hub/internal/platform/auth"
	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
)

// Identity serves the identity operations. (Each module names its handler type after itself so the
// server can embed them all.)
type Identity struct {
	svc *app.Service
	dev bool
}

// New creates the handlers. dev enables dev login (ADR-0011).
func New(svc *app.Service, dev bool) *Identity { return &Identity{svc: svc, dev: dev} }

// ListLoginProviders implements list_login_providers.
func (h *Identity) ListLoginProviders(context.Context, api.ListLoginProvidersRequestObject) (api.ListLoginProvidersResponseObject, error) {
	providers := []api.LoginProvider{}
	if h.dev {
		providers = append(providers, api.LoginProvider{Id: "dev", Name: "Dev login"})
	}
	return api.ListLoginProviders200JSONResponse{Data: providers}, nil
}

var errDevLoginDisabled = kernel.NotFound("dev_login_disabled", "dev login is only available in dev mode",
	"Sign in with a configured login provider (GET /v1/auth/providers).")

// CreateDevToken implements create_dev_token.
func (h *Identity) CreateDevToken(ctx context.Context, req api.CreateDevTokenRequestObject) (api.CreateDevTokenResponseObject, error) {
	if !h.dev {
		return nil, errDevLoginDisabled
	}
	email := strings.ToLower(strings.TrimSpace(string(req.Body.Email)))
	id := domain.ProviderIdentity{Provider: "dev", Subject: email, Email: email, DisplayName: deref(req.Body.DisplayName)}
	user, err := h.svc.SignIn(ctx, id)
	if err != nil {
		return nil, err
	}
	token, expires, err := h.svc.IssueToken(ctx, user.ID, deref(req.Body.TokenName))
	if err != nil {
		return nil, err
	}
	me, err := h.svc.Me(ctx, auth.Actor{Kind: auth.KindUser, ID: user.ID, UserID: user.ID})
	if err != nil {
		return nil, err
	}
	return api.CreateDevToken201JSONResponse{Token: token, TokenType: api.Bearer, ExpiresAt: expires, Me: toMe(me, auth.Actor{Kind: auth.KindUser, ID: user.ID})}, nil
}

// RevokeCurrentToken implements revoke_current_token.
func (h *Identity) RevokeCurrentToken(ctx context.Context, _ api.RevokeCurrentTokenRequestObject) (api.RevokeCurrentTokenResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.RevokeToken(ctx, a); err != nil {
		return nil, err
	}
	return api.RevokeCurrentToken204Response{}, nil
}

// GetMe implements get_me.
func (h *Identity) GetMe(ctx context.Context, _ api.GetMeRequestObject) (api.GetMeResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	me, err := h.svc.Me(ctx, a)
	if err != nil {
		return nil, err
	}
	return api.GetMe200JSONResponse(toMe(me, a)), nil
}

// ListUsers implements list_users.
func (h *Identity) ListUsers(ctx context.Context, req api.ListUsersRequestObject) (api.ListUsersResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	users, next, err := h.svc.ListUsers(ctx, deref(req.Params.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.ListUsers200JSONResponse{Data: make([]api.User, len(users))}
	for i, u := range users {
		out.Data[i] = toUser(u)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// GetAgent implements get_agent.
func (h *Identity) GetAgent(ctx context.Context, req api.GetAgentRequestObject) (api.GetAgentResponseObject, error) {
	if _, err := auth.Require(ctx); err != nil {
		return nil, err
	}
	a, err := h.svc.Agent(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	return api.GetAgent200JSONResponse(toAgent(a)), nil
}

// Authenticate is HTTP middleware that resolves "Authorization: Bearer" into the request's actor.
// Requests without credentials pass through unauthenticated; bad credentials fail with 401.
func Authenticate(svc *app.Service, fail func(http.ResponseWriter, *http.Request, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				next.ServeHTTP(w, r)
				return
			}
			scheme, token, ok := strings.Cut(header, " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") {
				fail(w, r, app.ErrInvalidToken)
				return
			}
			a, err := svc.Authenticate(r.Context(), strings.TrimSpace(token),
				r.Header.Get("Hub-Act-As"), r.Header.Get("Hub-Harness"), r.Header.Get("Hub-Session-Label"))
			if err != nil {
				fail(w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(auth.WithActor(r.Context(), a)))
		})
	}
}

func toUser(u store.User) api.User {
	out := api.User{Id: u.ID, Handle: u.Handle, DisplayName: u.DisplayName, Email: openapi_types.Email(u.Email), Role: api.UserRole(u.Role), CreatedAt: u.CreatedAt}
	if u.AvatarUrl != "" {
		out.AvatarUrl = &u.AvatarUrl
	}
	return out
}

func toAgent(a store.Agent) api.Agent {
	return api.Agent{Id: a.ID, Kind: api.AgentKind(a.Kind), Handle: a.Handle, DisplayName: a.DisplayName, OwnerUserId: a.OwnerUserID, CreatedAt: a.CreatedAt}
}

// ToMe maps the identity behind an actor to the API's Me; get_bootstrap embeds it too.
func ToMe(me app.Me, a auth.Actor) api.Me { return toMe(me, a) }

func toMe(me app.Me, a auth.Actor) api.Me {
	out := api.Me{User: toUser(me.User), Agent: toAgent(me.Agent)}
	if a.Kind == auth.KindAgent {
		out.ActingAs = api.Actor{Type: api.ActorTypeAgent, Id: me.Agent.ID, Handle: me.Agent.Handle, DisplayName: me.Agent.DisplayName}
	} else {
		out.ActingAs = api.Actor{Type: api.ActorTypeUser, Id: me.User.ID, Handle: me.User.Handle, DisplayName: me.User.DisplayName}
	}
	if a.Harness != "" || a.Label != "" {
		out.Via = &api.Via{}
		if a.Harness != "" {
			out.Via.Harness = &a.Harness
		}
		if a.Label != "" {
			out.Via.Label = &a.Label
		}
	}
	return out
}

func deref[T ~string](p *T) string {
	if p == nil {
		return ""
	}
	return string(*p)
}
