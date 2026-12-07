// Package httpapi implements the push operations of the generated API (ADR-0016).
package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/push/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Push serves the push operations.
type Push struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Push { return &Push{svc: svc} }

// GetPushConfig implements get_push_config.
func (h *Push) GetPushConfig(_ context.Context, _ api.GetPushConfigRequestObject) (api.GetPushConfigResponseObject, error) {
	enabled, key := h.svc.Config()
	return api.GetPushConfig200JSONResponse(api.PushConfig{Enabled: enabled, PublicKey: key}), nil
}

// AddPushSubscription implements add_push_subscription (x-person-only).
func (h *Push) AddPushSubscription(ctx context.Context, req api.AddPushSubscriptionRequestObject) (api.AddPushSubscriptionResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	sub, err := h.svc.Add(ctx, a, req.Params.IdempotencyKey, b.Endpoint, b.Keys.P256dh, b.Keys.Auth)
	if err != nil {
		return nil, err
	}
	return api.AddPushSubscription201JSONResponse(api.PushSubscription{Id: sub.ID, CreatedAt: sub.CreatedAt}), nil
}

// RemovePushSubscription implements remove_push_subscription (x-person-only).
func (h *Push) RemovePushSubscription(ctx context.Context, req api.RemovePushSubscriptionRequestObject) (api.RemovePushSubscriptionResponseObject, error) {
	a, err := auth.RequirePerson(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.Remove(ctx, a, req.SubscriptionId); err != nil {
		return nil, err
	}
	return api.RemovePushSubscription204Response{}, nil
}
