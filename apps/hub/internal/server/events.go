package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	identityapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	identityhttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/httpapi"
	inboxapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/inbox/app"
	messagingapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	messaginghttp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/httpapi"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/httpserver"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

const (
	// scopeOrg is the visibility scope of events everyone in the org sees (channels, people; ADR-0007).
	scopeOrg = "org"
	// streamBatch is how many events the stream reads from the log at a time.
	streamBatch = 200
	// streamHeartbeat is how often an idle stream sends a comment, so proxies keep it open. It also re-reads the
	// log, in case a commit notification was lost.
	streamHeartbeat = 20 * time.Second
)

// eventHandlers serve get_bootstrap and stream_events: a snapshot to start from, then the live event log.
type eventHandlers struct {
	events     *eventstore.Store
	wake       *eventstore.Listener
	identity   *identityapp.Service
	messaging  *messagingapp.Service
	inbox      *inboxapp.Service
	connected  connectedServices
	visibility auth.Visibility // decides non-org scopes; nil means they are never delivered
	logger     *slog.Logger
	onStream   func(delta int) // +1 when a stream opens, -1 when it ends (metrics); optional
}

// connectedServices says which kinds of connection the org has (the connections service).
type connectedServices interface {
	ConnectedServices(ctx context.Context) ([]string, error)
}

var errInvalidLastEventID = kernel.Invalid("invalid_last_event_id", "Last-Event-ID is not an event seq",
	"Send the id: (seq) of the last event you received, or leave the header out.")

// GetBootstrap implements get_bootstrap.
func (h *eventHandlers) GetBootstrap(ctx context.Context, _ api.GetBootstrapRequestObject) (api.GetBootstrapResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	// Head first: streaming from it may repeat a change the snapshot shows, but never misses one.
	seq, err := h.events.Head(ctx)
	if err != nil {
		return nil, err
	}
	me, err := h.identity.Me(ctx, a)
	if err != nil {
		return nil, err
	}
	views, err := h.messaging.MemberChannels(ctx, a)
	if err != nil {
		return nil, err
	}
	channels := make([]api.Channel, len(views))
	for i, v := range views {
		channels[i] = messaginghttp.ToChannel(v)
	}
	pending, err := h.inbox.PendingCount(ctx, a)
	if err != nil {
		return nil, err
	}
	connected, err := h.connected.ConnectedServices(ctx)
	if err != nil {
		return nil, err
	}
	return api.GetBootstrap200JSONResponse{Me: identityhttp.ToMe(me, a), Channels: channels, Seq: seq, InboxPending: pending, ConnectedServices: connected}, nil
}

// StreamEvents implements stream_events. The generated text/event-stream response copies an io.Reader and only
// flushes through http.Flusher, which our middleware hides; eventStream writes and flushes each frame itself.
func (h *eventHandlers) StreamEvents(ctx context.Context, req api.StreamEventsRequestObject) (api.StreamEventsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var after int64
	switch {
	case req.Params.LastEventID != nil:
		after, err = strconv.ParseInt(*req.Params.LastEventID, 10, 64)
		if err != nil || after < 0 {
			return nil, errInvalidLastEventID
		}
	case req.Params.After != nil:
		after = *req.Params.After
	default:
		if after, err = h.events.Head(ctx); err != nil {
			return nil, err
		}
	}
	return eventStream{ctx: ctx, h: h, actor: a, after: after}, nil
}

// eventStream is the stream_events response: SSE frames for every visible event after a seq, until the client
// disconnects or the server stops.
type eventStream struct {
	ctx   context.Context
	h     *eventHandlers
	actor auth.Actor
	after int64
}

func (s eventStream) VisitStreamEventsResponse(w http.ResponseWriter) error {
	ctx := s.ctx
	if s.h.onStream != nil {
		s.h.onStream(1)
		defer s.h.onStream(-1)
	}
	wake, unsubscribe := s.h.wake.Subscribe() // before the first read, so no commit goes unnoticed
	defer unsubscribe()
	heartbeat := time.NewTicker(streamHeartbeat)
	defer heartbeat.Stop()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no") // reverse proxies: don't buffer the stream
	w.WriteHeader(http.StatusOK)
	rc := http.NewResponseController(w)
	if rc.Flush() != nil {
		return nil // the client is gone
	}

	cursor := s.after
	for {
		// A revoked token, or a deactivated person (#97), ends the stream at once: the client reconnects and is
		// refused (a web session counts as signed out).
		if works, err := s.h.identity.TokenWorks(ctx, s.actor.TokenID); err != nil || !works {
			if err != nil {
				s.fail(err)
			}
			return nil
		}
		for {
			batch, err := s.h.events.ReadAfter(ctx, cursor, streamBatch)
			if err != nil {
				s.fail(err)
				return nil
			}
			if len(batch) == 0 {
				break
			}
			frames, err := s.h.frames(ctx, s.actor, batch)
			if err != nil {
				s.fail(err)
				return nil
			}
			cursor = batch[len(batch)-1].Seq
			if len(frames) > 0 {
				if _, err := w.Write(frames); err != nil || rc.Flush() != nil {
					return nil
				}
			}
			if len(batch) < streamBatch {
				break
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-httpserver.Stopping(ctx):
			return nil
		case <-wake:
		case <-heartbeat.C:
			if _, err := w.Write([]byte(": heartbeat\n\n")); err != nil || rc.Flush() != nil {
				return nil
			}
		}
	}
}

// fail logs a stream error; the response has started, so the client just sees the stream end and resumes.
func (s eventStream) fail(err error) {
	if s.ctx.Err() == nil {
		s.h.logger.ErrorContext(s.ctx, "event stream failed", "error", err, "request_id", httpserver.RequestID(s.ctx))
	}
}

// frames renders the events the actor may see as SSE: id = seq, event = type, data = the Event envelope.
func (h *eventHandlers) frames(ctx context.Context, a auth.Actor, batch []eventstore.Recorded) ([]byte, error) {
	visible, err := h.visible(ctx, a, batch)
	if err != nil || len(visible) == 0 {
		return nil, err
	}
	ids := make([]string, len(visible))
	for i, e := range visible {
		ids[i] = e.ActorID
	}
	profiles, err := h.identity.Profiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	for _, e := range visible {
		ev, err := envelope(e, profiles)
		if err != nil {
			return nil, err
		}
		data, err := json.Marshal(ev)
		if err != nil {
			return nil, fmt.Errorf("encode event %d: %w", e.Seq, err)
		}
		fmt.Fprintf(&buf, "id: %d\nevent: %s\ndata: %s\n\n", e.Seq, e.Type, data)
	}
	return buf.Bytes(), nil
}

// visible keeps the events the actor may see (ADR-0007): scope "org" for everyone, any other scope only when
// the visibility hook says so. It is the one place every read of the log goes through (the live stream, a replay
// from a cursor); the hub has no other way to read events as a caller.
func (h *eventHandlers) visible(ctx context.Context, a auth.Actor, batch []eventstore.Recorded) ([]eventstore.Recorded, error) {
	out := make([]eventstore.Recorded, 0, len(batch))
	decided := map[string]bool{}
	for _, e := range batch {
		// The scope an event is read under, not only the one it was stored with: a rule that hides an event from
		// someone applies to the ones already in the log too (identity: the allow-list, #860).
		scope := identityapp.ReadScope(e.Type, e.Scope)
		if scope != scopeOrg {
			ok, seen := decided[scope]
			if !seen {
				if h.visibility != nil {
					var err error
					if ok, err = h.visibility.Visible(ctx, a, scope); err != nil {
						return nil, fmt.Errorf("visibility of %s: %w", scope, err)
					}
				}
				decided[scope] = ok
			}
			if !ok {
				continue
			}
		}
		out = append(out, e)
	}
	return out, nil
}

func envelope(e eventstore.Recorded, profiles map[string]auth.Profile) (api.Event, error) {
	p, ok := profiles[e.ActorID]
	if !ok {
		p = auth.Profile{Kind: "system", ID: e.ActorID, Handle: e.ActorID, DisplayName: e.ActorID}
	}
	out := api.Event{
		Seq: e.Seq, Id: e.ID, Type: e.Type, OccurredAt: e.OccurredAt.UTC(), Subject: e.Subject,
		Actor: toActor(p),
	}
	// UseNumber keeps payload numbers exactly as stored.
	dec := json.NewDecoder(bytes.NewReader(e.Payload))
	dec.UseNumber()
	if err := dec.Decode(&out.Payload); err != nil {
		return api.Event{}, fmt.Errorf("decode %s payload (seq %d): %w", e.Type, e.Seq, err)
	}
	if e.Via.Credential != "" || e.Via.Harness != "" || e.Via.Label != "" || e.Via.Repo != "" || e.Via.RunnerID != "" || e.Via.Mode != "" || e.Via.SessionID != "" {
		out.Via = &api.Via{}
		if e.Via.Credential != "" {
			credential := api.ViaCredential(e.Via.Credential)
			out.Via.Credential = &credential
		}
		if e.Via.Harness != "" {
			out.Via.Harness = &e.Via.Harness
		}
		if e.Via.Label != "" {
			out.Via.Label = &e.Via.Label
		}
		if e.Via.Repo != "" {
			out.Via.Repo = &e.Via.Repo
		}
		if e.Via.Mode != "" {
			mode := api.WakeMode(e.Via.Mode)
			out.Via.Mode = &mode
		}
		if e.Via.SessionID != "" {
			out.Via.SessionId = &e.Via.SessionID
		}
		if e.Via.RunnerID != "" {
			out.Via.RunnerId = &e.Via.RunnerID
		}
	}
	return out, nil
}

func toActor(p auth.Profile) api.Actor {
	a := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		owner := toActor(*p.OnBehalfOf)
		a.OnBehalfOf = &owner
	}
	return a
}

// scopeVisibility adapts a function to auth.Visibility.
type scopeVisibility func(ctx context.Context, a auth.Actor, scope string) (bool, error)

// Visible implements auth.Visibility.
func (f scopeVisibility) Visible(ctx context.Context, a auth.Actor, scope string) (bool, error) {
	return f(ctx, a, scope)
}

// anyScope combines the modules' visibility hooks: an event is visible when any of them says so. Each hook answers
// only for the scopes it owns (messaging: space:<id>, inbox: actor:<id>) and says no to the rest.
func anyScope(hooks ...scopeVisibility) scopeVisibility {
	return func(ctx context.Context, a auth.Actor, scope string) (bool, error) {
		for _, h := range hooks {
			ok, err := h(ctx, a, scope)
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	}
}
