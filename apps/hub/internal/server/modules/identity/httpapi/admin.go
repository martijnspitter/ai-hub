package httpapi

import (
	"context"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// People management (#97) is for admins acting as themselves: the spec marks these operations `x-person-only`, and
// the app checks the admin role.

// DeactivateUser implements deactivate_user.
func (h *Identity) DeactivateUser(ctx context.Context, req api.DeactivateUserRequestObject) (api.DeactivateUserResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.svc.DeactivateUser(ctx, a, req.Params.IdempotencyKey, req.User)
	if err != nil {
		return nil, err
	}
	return api.DeactivateUser200JSONResponse(toUser(u)), nil
}

// ReactivateUser implements reactivate_user.
func (h *Identity) ReactivateUser(ctx context.Context, req api.ReactivateUserRequestObject) (api.ReactivateUserResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.svc.ReactivateUser(ctx, a, req.Params.IdempotencyKey, req.User)
	if err != nil {
		return nil, err
	}
	return api.ReactivateUser200JSONResponse(toUser(u)), nil
}

// SetUserRole implements set_user_role.
func (h *Identity) SetUserRole(ctx context.Context, req api.SetUserRoleRequestObject) (api.SetUserRoleResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.svc.SetUserRole(ctx, a, req.Params.IdempotencyKey, req.User, string(req.Body.Role))
	if err != nil {
		return nil, err
	}
	return api.SetUserRole200JSONResponse(toUser(u)), nil
}

// ListUserTokens implements list_user_tokens.
func (h *Identity) ListUserTokens(ctx context.Context, req api.ListUserTokensRequestObject) (api.ListUserTokensResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	tokens, next, err := h.svc.ListUserTokens(ctx, a, req.User, deref(req.Params.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.ListUserTokens200JSONResponse{Data: make([]api.ApiToken, len(tokens))}
	for i, t := range tokens {
		out.Data[i] = toAPIToken(t, a)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// RevokeUserTokens implements revoke_user_tokens.
func (h *Identity) RevokeUserTokens(ctx context.Context, req api.RevokeUserTokensRequestObject) (api.RevokeUserTokensResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.RevokeUserTokens(ctx, a, req.User); err != nil {
		return nil, err
	}
	return api.RevokeUserTokens204Response{}, nil
}

// RevokeUserToken implements revoke_user_token.
func (h *Identity) RevokeUserToken(ctx context.Context, req api.RevokeUserTokenRequestObject) (api.RevokeUserTokenResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.RevokeUserToken(ctx, a, req.User, req.TokenId); err != nil {
		return nil, err
	}
	return api.RevokeUserToken204Response{}, nil
}

// GetOrg implements get_org: public, the name only (ADR-0035).
func (h *Identity) GetOrg(ctx context.Context, _ api.GetOrgRequestObject) (api.GetOrgResponseObject, error) {
	name, err := h.svc.OrgName(ctx)
	if err != nil {
		return nil, err
	}
	return api.GetOrg200JSONResponse{Name: name}, nil
}

// GetOrgSettings implements get_org_settings.
func (h *Identity) GetOrgSettings(ctx context.Context, _ api.GetOrgSettingsRequestObject) (api.GetOrgSettingsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	s, err := h.svc.GetOrgSettings(ctx, a)
	if err != nil {
		return nil, err
	}
	return api.GetOrgSettings200JSONResponse(toOrgSettings(s)), nil
}

// SetOrg implements set_org.
func (h *Identity) SetOrg(ctx context.Context, req api.SetOrgRequestObject) (api.SetOrgResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	version, err := orgVersionOf(req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	s, seq, err := h.svc.SetOrg(ctx, a, req.Params.IdempotencyKey, version,
		domain.OrgChange{Name: req.Body.Name, Domains: req.Body.Domains, Emails: req.Body.Emails})
	if err != nil {
		return nil, err
	}
	o := toOrgSettings(s)
	return api.SetOrg200JSONResponse{
		Name: o.Name, NameSource: o.NameSource, Domains: o.Domains, Emails: o.Emails, AllowListSource: o.AllowListSource,
		UnmatchedPeople: o.UnmatchedPeople, Version: o.Version, Seq: seq,
	}, nil
}

func toOrgSettings(s app.OrgSettings) api.OrgSettings {
	return api.OrgSettings{
		Name: s.Name, NameSource: api.SettingSource(s.NameSource), Domains: s.Domains, Emails: s.Emails,
		AllowListSource: api.SettingSource(s.AllowListSource), UnmatchedPeople: s.UnmatchedPeople, Version: s.Version,
	}
}

var errInvalidOrgIfMatch = kernel.Invalid("invalid_if_match", `If-Match must be the settings' version as an entity tag, e.g. "2"`,
	"Read the settings (GET /v1/admin/org) and send their version.")

// orgVersionOf reads the settings' version from If-Match: an entity tag ("2"), or the bare number. 0 is the version before the first change.
func orgVersionOf(ifMatch string) (int, error) {
	raw := strings.TrimSpace(ifMatch)
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = raw[1 : len(raw)-1]
	}
	version, err := strconv.Atoi(raw)
	if err != nil || version < 0 {
		return 0, errInvalidOrgIfMatch
	}
	return version, nil
}
