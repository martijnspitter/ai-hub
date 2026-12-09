// Package httpapi implements the connection operations of the generated API (ADR-0016) and the GitHub webhook receiver.
package httpapi

import (
	"context"
	"io"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Connections serves the connection operations.
type Connections struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Connections { return &Connections{svc: svc} }

// ListConnections implements list_connections.
func (h *Connections) ListConnections(ctx context.Context, req api.ListConnectionsRequestObject) (api.ListConnectionsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit, after := 50, ""
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	if req.Params.After != nil {
		after = *req.Params.After
	}
	rows, next, err := h.svc.List(ctx, a, after, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListConnections200JSONResponse{Data: make([]api.Connection, len(rows))}
	for i, c := range rows {
		out.Data[i] = toConnection(c)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// CreateConnection implements create_connection.
func (h *Connections) CreateConnection(ctx context.Context, req api.CreateConnectionRequestObject) (api.CreateConnectionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body.Kind != domain.KindGitHub {
		return nil, domain.ErrInvalidKind
	}
	c, err := h.svc.CreateGitHub(ctx, a, req.Params.IdempotencyKey, app.GitHubSetup{
		AppID: req.Body.AppId, InstallationID: req.Body.InstallationId,
		PrivateKey: []byte(req.Body.PrivateKey), WebhookSecret: []byte(req.Body.WebhookSecret),
	})
	if err != nil {
		return nil, err
	}
	return api.CreateConnection201JSONResponse(toConnection(c)), nil
}

// GetConnection implements get_connection.
func (h *Connections) GetConnection(ctx context.Context, req api.GetConnectionRequestObject) (api.GetConnectionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	c, err := h.svc.Get(ctx, a, req.ConnectionId)
	if err != nil {
		return nil, err
	}
	return api.GetConnection200JSONResponse(toConnection(c)), nil
}

// RevokeConnection implements revoke_connection.
func (h *Connections) RevokeConnection(ctx context.Context, req api.RevokeConnectionRequestObject) (api.RevokeConnectionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	c, err := h.svc.Revoke(ctx, a, req.Params.IdempotencyKey, req.ConnectionId)
	if err != nil {
		return nil, err
	}
	return api.RevokeConnection200JSONResponse(toConnection(c)), nil
}

// ReceiveGithubWebhook implements receive_github_webhook: public, authenticated by the signature over the raw body.
func (h *Connections) ReceiveGithubWebhook(ctx context.Context, req api.ReceiveGithubWebhookRequestObject) (api.ReceiveGithubWebhookResponseObject, error) {
	body, err := io.ReadAll(io.LimitReader(req.Body, app.MaxWebhookBody+1))
	if err != nil {
		return nil, err
	}
	if len(body) > app.MaxWebhookBody {
		return nil, app.ErrBodyTooLarge
	}
	d := app.GitHubDelivery{Body: body}
	if v := req.Params.XGitHubDelivery; v != nil {
		d.ID = *v
	}
	if v := req.Params.XGitHubEvent; v != nil {
		d.Event = *v
	}
	if v := req.Params.XHubSignature256; v != nil {
		d.Signature = *v
	}
	if err := h.svc.ReceiveGitHub(ctx, d); err != nil {
		return nil, err
	}
	return api.ReceiveGithubWebhook202Response{}, nil
}

func toConnection(c store.Connection) api.Connection {
	return api.Connection{
		Id: c.ID, Kind: c.Kind, Status: c.Status, AppId: c.AppID, InstallationId: c.InstallationID,
		CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt, RevokedBy: c.RevokedBy, RevokedAt: c.RevokedAt,
	}
}
