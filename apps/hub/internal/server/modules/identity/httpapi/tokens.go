package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Token management is owner-only (ADR-0027): the spec marks these operations `x-person-only`, and the server
// refuses agent tokens for them before they get here (internal/server/api.go).

// CreateAgentToken implements create_agent_token.
func (h *Identity) CreateAgentToken(ctx context.Context, req api.CreateAgentTokenRequestObject) (api.CreateAgentTokenResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	name := ""
	if req.Body != nil {
		name = deref(req.Body.Name)
	}
	issued, err := h.svc.IssueAgentToken(ctx, a, name)
	if err != nil {
		return nil, err
	}
	me, err := h.svc.Me(ctx, a)
	if err != nil {
		return nil, err
	}
	return api.CreateAgentToken201JSONResponse{
		Token: issued.Token, TokenType: api.Bearer, Id: issued.ID, Name: issued.Name, ExpiresAt: issued.ExpiresAt,
		Agent: agentActor(issued.Agent, me.User),
	}, nil
}

// ListTokens implements list_tokens.
func (h *Identity) ListTokens(ctx context.Context, req api.ListTokensRequestObject) (api.ListTokensResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	tokens, next, err := h.svc.ListTokens(ctx, a, deref(req.Params.After), limit)
	if err != nil {
		return nil, err
	}
	out := api.ListTokens200JSONResponse{Data: make([]api.ApiToken, len(tokens))}
	for i, t := range tokens {
		out.Data[i] = toAPIToken(t, a)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// RevokeToken implements revoke_token.
func (h *Identity) RevokeToken(ctx context.Context, req api.RevokeTokenRequestObject) (api.RevokeTokenResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.RevokeTokenOf(ctx, a, req.TokenId); err != nil {
		return nil, err
	}
	return api.RevokeToken204Response{}, nil
}

// toAPIToken is a token without its secret; Current says whether a's request came with it.
func toAPIToken(t store.ApiToken, a auth.Actor) api.ApiToken {
	return api.ApiToken{
		Id: t.ID, Kind: api.ApiTokenKind(t.Kind), Name: t.Name, CreatedAt: t.CreatedAt, ExpiresAt: t.ExpiresAt,
		LastUsedAt: t.LastUsedAt, Current: t.ID == a.TokenID, RunnerId: t.RunnerID,
	}
}
