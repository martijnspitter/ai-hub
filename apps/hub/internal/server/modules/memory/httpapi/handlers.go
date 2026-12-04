// Package httpapi implements the agent memory operations of the generated API (ADR-0016).
package httpapi

import (
	"context"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/memory/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Memory serves the agent memory operations.
type Memory struct {
	svc *app.Service
}

// New creates the handlers.
func New(svc *app.Service) *Memory { return &Memory{svc: svc} }

// ListMemory implements list_memory.
func (h *Memory) ListMemory(ctx context.Context, req api.ListMemoryRequestObject) (api.ListMemoryResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	limit := 50
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	after := ""
	if req.Params.After != nil {
		after = *req.Params.After
	}
	entries, next, err := h.svc.List(ctx, a, after, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListMemory200JSONResponse{Data: make([]api.MemoryEntry, len(entries))}
	for i, e := range entries {
		out.Data[i] = toEntry(e)
	}
	if next != "" {
		out.NextCursor = &next
	}
	return out, nil
}

// AddMemoryEntry implements add_memory_entry.
func (h *Memory) AddMemoryEntry(ctx context.Context, req api.AddMemoryEntryRequestObject) (api.AddMemoryEntryResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	e, err := h.svc.Add(ctx, a, req.Params.IdempotencyKey, req.Body.Text)
	if err != nil {
		return nil, err
	}
	return api.AddMemoryEntry201JSONResponse(toEntry(e)), nil
}

// EditMemoryEntry implements edit_memory_entry.
func (h *Memory) EditMemoryEntry(ctx context.Context, req api.EditMemoryEntryRequestObject) (api.EditMemoryEntryResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	version, err := versionOf(req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	e, err := h.svc.Edit(ctx, a, req.Params.IdempotencyKey, req.EntryId, version, req.Body.Text)
	if err != nil {
		return nil, err
	}
	return api.EditMemoryEntry200JSONResponse(toEntry(e)), nil
}

// DeleteMemoryEntry implements delete_memory_entry.
func (h *Memory) DeleteMemoryEntry(ctx context.Context, req api.DeleteMemoryEntryRequestObject) (api.DeleteMemoryEntryResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.Delete(ctx, a, req.Params.IdempotencyKey, req.EntryId); err != nil {
		return nil, err
	}
	return api.DeleteMemoryEntry204Response{}, nil
}

var errInvalidIfMatch = kernel.Invalid("invalid_if_match", `If-Match must be the entry's version as an entity tag, e.g. "1"`,
	"List the memory (GET /v1/me/agent/memory) and send the entry's version.")

// versionOf reads an entry version from If-Match: an entity tag ("3"), or the bare number.
func versionOf(ifMatch string) (int, error) {
	raw := strings.TrimSpace(ifMatch)
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = raw[1 : len(raw)-1]
	}
	version, err := strconv.Atoi(raw)
	if err != nil || version < 1 {
		return 0, errInvalidIfMatch
	}
	return version, nil
}

func toEntry(e app.Entry) api.MemoryEntry {
	return api.MemoryEntry{
		Id: e.Entry.ID, Text: e.Entry.Text, Version: int(e.Entry.Version), CreatedAt: e.Entry.CreatedAt, UpdatedAt: e.Entry.UpdatedAt,
		Author: toActor(e.Author),
	}
}

func toActor(p auth.Profile) api.Actor {
	a := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		owner := toActor(*p.OnBehalfOf)
		a.OnBehalfOf = &owner
	}
	return a
}
