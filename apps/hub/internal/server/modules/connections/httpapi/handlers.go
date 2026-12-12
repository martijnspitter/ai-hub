// Package httpapi implements the connection operations of the generated API (ADR-0016), the GitHub and Linear webhook receivers
// and the linking of a thread to a Linear issue.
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
	var c store.Connection
	switch req.Body.Kind {
	case domain.KindGitHub:
		if req.Body.AppId == nil || req.Body.InstallationId == nil || req.Body.PrivateKey == nil {
			return nil, domain.ErrInvalidApp
		}
		c, err = h.svc.CreateGitHub(ctx, a, req.Params.IdempotencyKey, app.GitHubSetup{
			AppID: *req.Body.AppId, InstallationID: *req.Body.InstallationId,
			PrivateKey: []byte(*req.Body.PrivateKey), WebhookSecret: []byte(req.Body.WebhookSecret),
		})
	case domain.KindLinear:
		if req.Body.ApiKey == nil {
			return nil, app.ErrInvalidAPIKey
		}
		c, err = h.svc.CreateLinear(ctx, a, req.Params.IdempotencyKey, app.LinearSetup{APIKey: []byte(*req.Body.ApiKey), WebhookSecret: []byte(req.Body.WebhookSecret)})
	default:
		return nil, domain.ErrInvalidKind
	}
	if err != nil {
		return nil, err
	}
	return api.CreateConnection201JSONResponse(toConnection(app.Connection{Connection: c})), nil
}

// ReceiveLinearWebhook implements receive_linear_webhook: public, authenticated by the signature over the raw body.
func (h *Connections) ReceiveLinearWebhook(ctx context.Context, req api.ReceiveLinearWebhookRequestObject) (api.ReceiveLinearWebhookResponseObject, error) {
	p := req.Params
	err := withWebhookBody(req.Body, func(body []byte) error {
		return h.svc.ReceiveLinear(ctx, app.LinearDelivery{ID: valueOf(p.LinearDelivery), Event: valueOf(p.LinearEvent), Signature: valueOf(p.LinearSignature), Body: body})
	})
	return api.ReceiveLinearWebhook202Response{}, err
}

// LinkThreadIssue implements link_thread_issue.
func (h *Connections) LinkThreadIssue(ctx context.Context, req api.LinkThreadIssueRequestObject) (api.LinkThreadIssueResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	l, err := h.svc.LinkThreadIssue(ctx, a, req.Params.IdempotencyKey, req.ThreadId, req.Body.Issue)
	if err != nil {
		return nil, err
	}
	return api.LinkThreadIssue200JSONResponse(toIssueLink(l)), nil
}

// UnlinkThreadIssue implements unlink_thread_issue.
func (h *Connections) UnlinkThreadIssue(ctx context.Context, req api.UnlinkThreadIssueRequestObject) (api.UnlinkThreadIssueResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	l, err := h.svc.UnlinkThreadIssue(ctx, a, req.Params.IdempotencyKey, req.ThreadId, req.IssueKey)
	if err != nil {
		return nil, err
	}
	return api.UnlinkThreadIssue200JSONResponse(toIssueLink(l)), nil
}

func toIssueLink(l app.IssueLink) api.ThreadIssueLink {
	return api.ThreadIssueLink{ThreadId: l.ThreadID, Issue: l.Issue, Linked: l.Linked}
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
	p := req.Params
	err := withWebhookBody(req.Body, func(body []byte) error {
		return h.svc.ReceiveGitHub(ctx, app.GitHubDelivery{ID: valueOf(p.XGitHubDelivery), Event: valueOf(p.XGitHubEvent), Signature: valueOf(p.XHubSignature256), Body: body})
	})
	return api.ReceiveGithubWebhook202Response{}, err
}

func toConnection(c app.Connection) api.Connection {
	out := api.Connection{
		Id: c.ID, Kind: c.Kind, Status: c.Status, AppId: c.AppID, InstallationId: c.InstallationID,
		CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt, RevokedBy: c.RevokedBy, RevokedAt: c.RevokedAt,
		LastDeliveryAt: c.Health.LastDeliveryAt, LastRejectedAt: c.Health.LastRejectedAt,
	}
	if c.Health.LastRejectedReason != "" {
		out.LastRejectedReason = &c.Health.LastRejectedReason
	}
	if c.Workspace != "" {
		out.Workspace = &c.Workspace
		out.Teams = &c.Teams
	}
	return out
}

// withWebhookBody reads a delivery's raw body, at most app.MaxWebhookBody bytes (what an unauthenticated caller can make the hub
// hold), and hands it to receive.
func withWebhookBody(r io.Reader, receive func(body []byte) error) error {
	body, err := io.ReadAll(io.LimitReader(r, app.MaxWebhookBody+1))
	if err != nil {
		return err
	}
	if len(body) > app.MaxWebhookBody {
		return app.ErrBodyTooLarge
	}
	return receive(body)
}

// valueOf is a header's value, "" when the caller sent none.
func valueOf(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
