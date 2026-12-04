package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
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
