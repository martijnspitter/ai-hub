// Package httpapi implements the identity operations of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Identity serves the identity operations. (Each module names its handler type after itself so the
// server can embed them all.)
type Identity struct {
	svc          *app.Service
	dev          bool
	devLogin     bool
	publicURL    string
	google       app.LoginProvider
	googleDevice app.DeviceLoginProvider
}

// Config says how people may sign in (ADR-0011).
type Config struct {
	// Dev enables dev login.
	Dev bool
	// PublicURL is the hub's public URL; Google sends browsers back to PublicURL + /v1/auth/google/callback.
	PublicURL string
	// Google signs people in to the web app; nil disables it.
	Google app.LoginProvider
	// GoogleDevice signs people in on the CLI (device flow); nil disables it.
	GoogleDevice app.DeviceLoginProvider
	// DevLogin enables dev login (email only, dev mode only): see config.DevLoginEnabled.
	DevLogin bool
}

// New creates the handlers.
func New(svc *app.Service, cfg Config) *Identity {
	return &Identity{
		svc: svc, dev: cfg.Dev, devLogin: cfg.DevLogin, publicURL: strings.TrimRight(cfg.PublicURL, "/"), google: cfg.Google, googleDevice: cfg.GoogleDevice,
	}
}

// ListLoginProviders implements list_login_providers.
func (h *Identity) ListLoginProviders(context.Context, api.ListLoginProvidersRequestObject) (api.ListLoginProvidersResponseObject, error) {
	providers := []api.LoginProvider{}
	if h.devLogin {
		providers = append(providers, api.LoginProvider{Id: domain.ProviderDev, Name: "Dev login"})
	}
	if h.google != nil {
		providers = append(providers, api.LoginProvider{Id: domain.ProviderGoogle, Name: "Google"})
	}
	return api.ListLoginProviders200JSONResponse{Data: providers}, nil
}

var errDevLoginDisabled = kernel.NotFound("dev_login_disabled", "dev login is not available on this hub",
	"Sign in with a configured login provider (GET /v1/auth/providers). In dev mode with Google configured, set HUB_DEV_LOGIN=true to enable dev login too.")

// CreateDevToken implements create_dev_token.
func (h *Identity) CreateDevToken(ctx context.Context, req api.CreateDevTokenRequestObject) (api.CreateDevTokenResponseObject, error) {
	token, expires, me, err := h.devSignIn(ctx, string(req.Body.Email), deref(req.Body.DisplayName), deref(req.Body.TokenName))
	if err != nil {
		return nil, err
	}
	return api.CreateDevToken201JSONResponse{Token: token, TokenType: api.Bearer, ExpiresAt: expires, Me: me}, nil
}

// devSignIn signs in with dev login (creating the person on first use) and issues a token named tokenName.
func (h *Identity) devSignIn(ctx context.Context, email, displayName, tokenName string) (string, time.Time, api.Me, error) {
	if !h.devLogin {
		return "", time.Time{}, api.Me{}, errDevLoginDisabled
	}
	email = domain.NormalizeEmail(email)
	// Dev mode trusts the email it's given: that's what makes it dev login.
	id := domain.ProviderIdentity{Provider: domain.ProviderDev, Subject: email, Email: email, EmailVerified: true, DisplayName: displayName}
	user, err := h.svc.SignIn(ctx, id)
	if err != nil {
		return "", time.Time{}, api.Me{}, err
	}
	token, expires, err := h.svc.IssueToken(ctx, user.ID, tokenName)
	if err != nil {
		return "", time.Time{}, api.Me{}, err
	}
	me, err := h.meOf(ctx, user)
	return token, expires, me, err
}

// meOf is the API's Me for a person who just signed in.
func (h *Identity) meOf(ctx context.Context, user store.User) (api.Me, error) {
	actor := auth.Actor{Kind: auth.KindUser, ID: user.ID, UserID: user.ID, Credential: auth.CredentialPerson}
	me, err := h.svc.Me(ctx, actor)
	if err != nil {
		return api.Me{}, err
	}
	return toMe(me, actor), nil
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

// SetMe implements set_me (x-person-only).
func (h *Identity) SetMe(ctx context.Context, req api.SetMeRequestObject) (api.SetMeResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	version, err := userVersionOf(req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	me, seq, err := h.svc.SetMe(ctx, a, req.Params.IdempotencyKey, version, req.Body.DisplayName)
	if err != nil {
		return nil, err
	}
	return api.SetMe200JSONResponse{User: toUser(me.User), Agent: toAgent(me.Agent), Seq: seq}, nil
}

var errInvalidUserIfMatch = kernel.Invalid("invalid_if_match", `If-Match must be your user version as an entity tag, e.g. "1"`,
	"Read yourself (GET /v1/me) and send user.version.")

// userVersionOf reads the user's version from If-Match: an entity tag ("1"), or the bare number.
func userVersionOf(ifMatch string) (int, error) {
	raw := strings.TrimSpace(ifMatch)
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = raw[1 : len(raw)-1]
	}
	version, err := strconv.Atoi(raw)
	if err != nil || version < 1 {
		return 0, errInvalidUserIfMatch
	}
	return version, nil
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

// actAsHeader was how agents used to act as themselves with their owner's token. The token alone decides the actor
// now (ADR-0027), so a request that still sends it fails instead of silently acting as the token's actor.
const actAsHeader = "Hub-Act-As"

// Authenticate is HTTP middleware that resolves the request's actor from "Authorization: Bearer" or, for the web
// app, the session cookie (cookieAuth). Requests without credentials pass through unauthenticated; a bad bearer token
// fails with 401. An invalid or expired session cookie counts as signed out, so a browser can still sign in again.
// Unsafe requests that carry the cookie need the CSRF header (csrfHeader); bearer requests ignore the cookie. The web
// session is always the person: a cookie holding an agent token counts as signed out too.
func Authenticate(svc *app.Service, fail func(http.ResponseWriter, *http.Request, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, sent := r.Header[actAsHeader]; sent {
				fail(w, r, app.ErrActAsRemoved)
				return
			}
			token, fromCookie, err := credentials(r)
			if err != nil {
				fail(w, r, err)
				return
			}
			if token == "" {
				next.ServeHTTP(w, r)
				return
			}
			a, err := svc.Authenticate(r.Context(), token, r.Header.Get("Hub-Harness"), r.Header.Get("Hub-Session-Label"), r.Header.Get("Hub-Repo"))
			switch {
			case fromCookie && (errors.Is(err, app.ErrInvalidToken) || err == nil && a.Credential != auth.CredentialPerson):
				next.ServeHTTP(w, r)
				return
			case err != nil:
				fail(w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(auth.WithActor(r.Context(), a)))
		})
	}
}

// credentials returns the request's token: the bearer token, else the session cookie (checked for the CSRF header).
func credentials(r *http.Request) (token string, fromCookie bool, err error) {
	if header := r.Header.Get("Authorization"); header != "" {
		scheme, token, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			return "", false, app.ErrInvalidToken
		}
		return strings.TrimSpace(token), false, nil
	}
	cookie, err := r.Cookie(SessionCookie)
	if err != nil || cookie.Value == "" {
		return "", false, nil
	}
	if !safeMethod(r.Method) && r.Header.Get(csrfHeader) == "" {
		return "", false, errCSRFHeaderMissing
	}
	return cookie.Value, true, nil
}

func toUser(u store.User) api.User {
	out := api.User{
		Id: u.ID, Handle: u.Handle, DisplayName: u.DisplayName, Email: openapi_types.Email(u.Email), Role: api.UserRole(u.Role),
		Version: ptrTo(int(u.Version)), CreatedAt: u.CreatedAt, DeactivatedAt: u.DeactivatedAt,
	}
	if u.AvatarUrl != "" {
		out.AvatarUrl = &u.AvatarUrl
	}
	return out
}

func toAgent(a store.Agent) api.Agent {
	out := api.Agent{
		Id: a.ID, Kind: api.AgentKind(a.Kind), Handle: a.Handle, DisplayName: a.DisplayName, OwnerUserId: a.OwnerUserID,
		CreatedAt: a.CreatedAt, DeactivatedAt: a.DeactivatedAt,
	}
	if a.CustomName != "" {
		out.CustomName = &a.CustomName
	}
	return out
}

// ToMe maps the identity behind an actor to the API's Me; get_bootstrap embeds it too.
func ToMe(me app.Me, a auth.Actor) api.Me { return toMe(me, a) }

func toMe(me app.Me, a auth.Actor) api.Me {
	out := api.Me{User: toUser(me.User), Agent: toAgent(me.Agent)}
	if a.Kind == auth.KindAgent {
		out.ActingAs = agentActor(me.Agent, me.User)
	} else {
		out.ActingAs = userActor(me.User)
	}
	if a.Credential != "" || a.Harness != "" || a.Label != "" || a.Repo != "" {
		out.Via = &api.Via{}
		if a.Session != nil && a.Session.SessionID != "" {
			out.Via.SessionId = &a.Session.SessionID
		}
		if a.Session != nil && a.Session.Mode != "" {
			mode := api.WakeMode(a.Session.Mode)
			out.Via.Mode = &mode
		}
		if a.Credential != "" {
			credential := api.ViaCredential(a.Credential)
			out.Via.Credential = &credential
		}
		if a.Harness != "" {
			out.Via.Harness = &a.Harness
		}
		if a.Label != "" {
			out.Via.Label = &a.Label
		}
		if a.RunnerID != "" {
			out.Via.RunnerId = &a.RunnerID
		}
		if a.Repo != "" {
			out.Via.Repo = &a.Repo
		}
	}
	if a.Session != nil {
		out.Session = &api.MeSession{Scope: api.MeSessionScope(a.Session.Scope), SessionId: a.Session.SessionID}
		if a.Session.ThreadID != "" {
			out.Session.ThreadId = &a.Session.ThreadID
		}
		if a.Session.Mode != "" {
			mode := api.WakeMode(a.Session.Mode)
			out.Session.Mode = &mode
		}
		if len(a.Session.TriggerIDs) > 0 {
			ids := slices.Clone(a.Session.TriggerIDs)
			out.Session.TriggerActorIds = &ids
		}
	}
	return out
}

func userActor(u store.User) api.Actor {
	return api.Actor{Type: api.ActorTypeUser, Id: u.ID, Handle: u.Handle, DisplayName: u.DisplayName}
}

// agentActor is a personal agent with the person it acts for (ADR-0027).
func agentActor(agent store.Agent, owner store.User) api.Actor {
	onBehalfOf := userActor(owner)
	return api.Actor{Type: api.ActorTypeAgent, Id: agent.ID, Handle: agent.Handle, DisplayName: agent.DisplayName, OnBehalfOf: &onBehalfOf}
}

func ptrTo[T any](v T) *T { return &v }

func deref[T ~string](p *T) string {
	if p == nil {
		return ""
	}
	return string(*p)
}
