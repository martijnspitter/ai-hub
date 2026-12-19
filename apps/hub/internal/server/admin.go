package server

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	artifactsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/artifacts/events"
	asksdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	connectionsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/events"
	extensionsevents "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/events"
	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	identitydomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	sessionsdomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/sessions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// adminHandlers serve running the hub. Every operation is for admins acting as themselves.
type adminHandlers struct {
	events   *eventstore.Store
	identity *identityapp.Service
}

// RebuildProjections replays the event log into fresh read models (eventstore.Store.Rebuild). It is idempotent,
// so the Idempotency-Key needs no replay.
func (h *adminHandlers) RebuildProjections(ctx context.Context, req api.RebuildProjectionsRequestObject) (api.RebuildProjectionsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.identity.RequireAdmin(ctx, a); err != nil {
		return nil, err
	}
	out, err := h.events.Rebuild(ctx, req.Body.Projection)
	if err != nil {
		return nil, err
	}
	return api.RebuildProjections200JSONResponse{Projections: out.Projections, Events: int64(out.Events), Seq: out.Seq}, nil
}

// auditedTypes are the event types of the admin audit log (#294): what changed who can do what. Who may
// join and the Org's name are events (ADR-0035); a sign-in linked to a person is `user.login_linked`.
// Every token minted or ended is `token.issued` / `token.revoked` (#334); a session token also has its own
// `session.token_issued` with the turn's details.
var auditedTypes = []string{
	identitydomain.TypeOrgNamed, identitydomain.TypeOrgAllowListChanged,
	identitydomain.TypeUserRoleChanged, identitydomain.TypeUserDeactivated, identitydomain.TypeUserReactivated,
	identitydomain.TypeTokensRevoked, identitydomain.TypeLoginLinked, identitydomain.TypeTokenIssued, identitydomain.TypeTokenRevoked,
	identitydomain.TypeRunnerRegistered, identitydomain.TypeRunnerRevoked,
	sessionsdomain.TypeSessionTokenIssued,
	asksdomain.TypeGrantCreated, asksdomain.TypeGrantRevoked, asksdomain.TypePolicyChanged,
	connectionsevents.TypeConnectionCreated, connectionsevents.TypeConnectionRevoked,
	artifactsevents.TypeArtifactDiffWithheld,
	extensionsevents.TypeExtensionOffered, extensionsevents.TypeExtensionWithdrawn, extensionsevents.TypeCommandTurnedOff,
	extensionsevents.TypeCommandTurnedOn,
}

const (
	auditDefaultLimit = 50
	auditMaxLimit     = 200
)

// ListAuditLog reads the audited events, newest first. It is a view over the event log, so it needs no read model of
// its own and a rebuild never changes it. Admins only (person-only in the spec, and no x-session-scope).
func (h *adminHandlers) ListAuditLog(ctx context.Context, req api.ListAuditLogRequestObject) (api.ListAuditLogResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.identity.RequireAdmin(ctx, a); err != nil {
		return nil, err
	}
	types := auditedTypes
	if req.Params.Type != nil && *req.Params.Type != "" {
		if !slices.Contains(auditedTypes, *req.Params.Type) {
			return nil, kernel.Invalid("invalid_audit_type", fmt.Sprintf("%q is not an audited event type", *req.Params.Type),
				"The audit log holds: "+strings.Join(auditedTypes, ", ")+".")
		}
		types = []string{*req.Params.Type}
	}
	var before int64
	if req.Params.After != nil && *req.Params.After != "" {
		if before, err = strconv.ParseInt(*req.Params.After, 10, 64); err != nil || before < 1 {
			return nil, kernel.Invalid("invalid_cursor", "after is not a cursor of this list", "Use the next_cursor of the previous page.")
		}
	}
	limit := auditDefaultLimit
	if req.Params.Limit != nil && *req.Params.Limit > 0 {
		limit = min(*req.Params.Limit, auditMaxLimit)
	}
	rows, err := h.events.ReadTypesBefore(ctx, types, before, limit+1)
	if err != nil {
		return nil, err
	}
	var next *string
	if len(rows) > limit {
		rows = rows[:limit]
		c := strconv.FormatInt(rows[len(rows)-1].Seq, 10)
		next = &c
	}
	ids := make([]string, 0, len(rows))
	for _, e := range rows {
		ids = append(ids, e.ActorID)
	}
	profiles, err := h.identity.Profiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]api.Event, 0, len(rows))
	for _, e := range rows {
		ev, err := envelope(e, profiles)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return api.ListAuditLog200JSONResponse{Data: out, NextCursor: next}, nil
}
