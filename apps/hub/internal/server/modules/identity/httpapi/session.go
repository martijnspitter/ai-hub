package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// The web app's session (cookieAuth in packages/api/openapi.yaml): an API token from the same hashed token store as the CLI's,
// carried in an HttpOnly cookie because browsers' EventSource can't send an Authorization header.
const (
	// SessionCookie is the name of the session cookie.
	SessionCookie = "hub_session"
	// sessionCookiePath limits the cookie to the API.
	sessionCookiePath = "/v1"
	// sessionTokenName is how web sessions are listed among a person's tokens.
	sessionTokenName = "web session"
	// csrfHeader must accompany every unsafe request authenticated by the cookie. Browsers send custom headers
	// cross-origin only after a CORS preflight, which the hub never grants, so a forged form or fetch can't set it.
	csrfHeader = "Hub-CSRF"
)

var errCSRFHeaderMissing = kernel.Forbidden("csrf_header_missing",
	"requests authenticated by the session cookie must send the Hub-CSRF header",
	"Send `Hub-CSRF: 1` with every POST, PUT, PATCH and DELETE from the web app.")

func safeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

// sessionCookie builds the Set-Cookie value. Secure outside dev mode: dev mode serves plain HTTP on localhost.
func (h *Identity) sessionCookie(token string, expires time.Time) string {
	c := &http.Cookie{
		Name: SessionCookie, Value: token, Path: sessionCookiePath, Expires: expires.UTC(),
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: !h.dev,
	}
	return c.String()
}

func (h *Identity) clearedSessionCookie() string {
	c := &http.Cookie{
		Name: SessionCookie, Path: sessionCookiePath, MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: !h.dev,
	}
	return c.String()
}

// CreateDevSession implements create_dev_session.
func (h *Identity) CreateDevSession(ctx context.Context, req api.CreateDevSessionRequestObject) (api.CreateDevSessionResponseObject, error) {
	token, expires, me, err := h.devSignIn(ctx, string(req.Body.Email), deref(req.Body.DisplayName), sessionTokenName)
	if err != nil {
		return nil, err
	}
	cookie := h.sessionCookie(token, expires)
	return api.CreateDevSession201JSONResponse{
		Body:    api.Session{ExpiresAt: expires, Me: me},
		Headers: api.CreateDevSession201ResponseHeaders{SetCookie: &cookie},
	}, nil
}

// DeleteSession implements delete_session. It only ever revokes the cookie's session, never a bearer token.
func (h *Identity) DeleteSession(ctx context.Context, req api.DeleteSessionRequestObject) (api.DeleteSessionResponseObject, error) {
	if req.Params.HubSession != nil && *req.Params.HubSession != "" {
		if err := h.svc.RevokeTokenValue(ctx, *req.Params.HubSession); err != nil {
			return nil, err
		}
	}
	cookie := h.clearedSessionCookie()
	return api.DeleteSession204Response{Headers: api.DeleteSession204ResponseHeaders{SetCookie: &cookie}}, nil
}
