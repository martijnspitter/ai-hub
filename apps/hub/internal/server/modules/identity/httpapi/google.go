package httpapi

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

const (
	// googleCallbackPath is Google's redirect URI, relative to the public URL (register it with the Google client).
	googleCallbackPath = "/v1/auth/google/callback"
	// loginStateCookie binds a web sign-in to the browser that started it, so nobody can finish their own sign-in
	// in someone else's browser (login CSRF). It holds the OAuth state.
	loginStateCookie     = "hub_login_state"
	loginStateCookiePath = "/v1/auth/google"
	loginStateMaxAge     = 10 * time.Minute
	// loginErrorParam tells the web app why a web sign-in failed: /?login_error=<problem code>.
	loginErrorParam = "login_error"
)

var (
	errGoogleLoginDisabled = kernel.NotFound("google_login_disabled", "this hub has no Google sign-in configured",
		"Ask the hub's admin to set HUB_GOOGLE_CLIENT_ID and HUB_GOOGLE_CLIENT_SECRET (see GET /v1/auth/providers).")
	errDeviceLoginDisabled = kernel.NotFound("device_login_disabled", "this hub has no device sign-in configured",
		"Ask the hub's admin to set HUB_GOOGLE_DEVICE_CLIENT_ID and HUB_GOOGLE_DEVICE_CLIENT_SECRET.")
	errGoogleSignInCancelled = kernel.Forbidden("google_sign_in_cancelled", "the sign-in was cancelled at Google",
		"Sign in again and allow the hub to see your name and email address.")
)

// StartGoogleLogin implements start_google_login.
func (h *Identity) StartGoogleLogin(ctx context.Context, _ api.StartGoogleLoginRequestObject) (api.StartGoogleLoginResponseObject, error) {
	if h.google == nil {
		return nil, errGoogleLoginDisabled
	}
	authURL, state, err := h.svc.StartWebLogin(ctx, h.google, h.redirectBase(ctx)+googleCallbackPath)
	if err != nil {
		return nil, err
	}
	cookie := (&http.Cookie{
		Name: loginStateCookie, Value: state, Path: loginStateCookiePath, MaxAge: int(loginStateMaxAge / time.Second),
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: !h.dev,
	}).String()
	return api.StartGoogleLogin302Response{Headers: api.StartGoogleLogin302ResponseHeaders{Location: &authURL, SetCookie: &cookie}}, nil
}

// FinishGoogleLogin implements finish_google_login. A browser lands here, so failures a person can act on
// redirect into the web app with their problem code instead of answering with JSON.
func (h *Identity) FinishGoogleLogin(ctx context.Context, req api.FinishGoogleLoginRequestObject) (api.FinishGoogleLoginResponseObject, error) {
	if h.google == nil {
		return nil, errGoogleLoginDisabled
	}
	p := req.Params
	if deref(p.Error) != "" {
		return loginFailed(errGoogleSignInCancelled), nil
	}
	user, err := h.svc.FinishWebLogin(ctx, h.google, deref(p.State), deref(p.HubLoginState), deref(p.Code))
	if ke := (*kernel.Error)(nil); errors.As(err, &ke) {
		return loginFailed(ke), nil
	}
	if err != nil {
		return nil, err
	}
	token, expires, err := h.svc.IssueToken(ctx, user.ID, sessionTokenName)
	if err != nil {
		return nil, err
	}
	location, cookie := "/", h.sessionCookie(token, expires)
	return api.FinishGoogleLogin302Response{Headers: api.FinishGoogleLogin302ResponseHeaders{Location: &location, SetCookie: &cookie}}, nil
}

func loginFailed(e *kernel.Error) api.FinishGoogleLogin302Response {
	location := "/?" + url.Values{loginErrorParam: {e.Code}}.Encode()
	return api.FinishGoogleLogin302Response{Headers: api.FinishGoogleLogin302ResponseHeaders{Location: &location}}
}

// redirectBase is where Google sends the browser back: the public URL, except in dev mode, where the browser may
// use either localhost or 127.0.0.1 (both registered with the Google client): the state cookie only comes back to
// the host that set it.
func (h *Identity) redirectBase(ctx context.Context) string {
	if h.dev {
		if host := httpserver.RequestHost(ctx); isLoopbackHost(host) {
			return "http://" + host
		}
	}
	return h.publicURL
}

func isLoopbackHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// StartDeviceLogin implements start_device_login.
func (h *Identity) StartDeviceLogin(ctx context.Context, req api.StartDeviceLoginRequestObject) (api.StartDeviceLoginResponseObject, error) {
	if h.googleDevice == nil {
		return nil, errDeviceLoginDisabled
	}
	tokenName := ""
	if req.Body != nil {
		tokenName = deref(req.Body.TokenName)
	}
	dl, err := h.svc.StartDeviceLogin(ctx, h.googleDevice, tokenName)
	if err != nil {
		return nil, err
	}
	return api.StartDeviceLogin201JSONResponse{
		DeviceCode: dl.DeviceCode, UserCode: dl.UserCode, VerificationUrl: dl.VerificationURL,
		ExpiresAt: dl.ExpiresAt, Interval: int(dl.Interval / time.Second),
	}, nil
}

// PollDeviceLogin implements poll_device_login.
func (h *Identity) PollDeviceLogin(ctx context.Context, req api.PollDeviceLoginRequestObject) (api.PollDeviceLoginResponseObject, error) {
	if h.googleDevice == nil {
		return nil, errDeviceLoginDisabled
	}
	poll, err := h.svc.PollDeviceLogin(ctx, h.googleDevice, req.Body.DeviceCode)
	if err != nil {
		return nil, err
	}
	if poll.Token == "" {
		status := api.Pending
		if poll.SlowDown {
			status = api.SlowDown
		}
		return api.PollDeviceLogin202JSONResponse{Status: status, Interval: int(poll.Interval / time.Second)}, nil
	}
	me, err := h.meOf(ctx, poll.User)
	if err != nil {
		return nil, err
	}
	return api.PollDeviceLogin201JSONResponse{Token: poll.Token, TokenType: api.Bearer, ExpiresAt: poll.ExpiresAt, Me: me}, nil
}
