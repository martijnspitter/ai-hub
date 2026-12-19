package httpapi

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// anchorOf is the anchor a request carries, as the domain knows it; nil for none. Whether it is true is the hub's to check.
func anchorOf(in *api.DiffAnchor) *diffanchor.Anchor {
	if in == nil {
		return nil
	}
	a := diffanchor.Anchor{Kind: string(in.Kind), DiffID: in.DiffId, Path: in.Path, Hunk: str(in.Hunk)}
	if in.Side != nil {
		a.Side = string(*in.Side)
	}
	a.Line, a.EndLine = intOf(in.Line), intOf(in.EndLine)
	return &a
}

func intOf(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func optionalInt(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
}

func toDiffAnchor(a diffanchor.Anchor) api.DiffAnchor {
	out := api.DiffAnchor{Kind: api.DiffAnchorKind(a.Kind), DiffId: a.DiffID, Path: a.Path, Hunk: optional(a.Hunk), Line: optionalInt(a.Line), EndLine: optionalInt(a.EndLine)}
	if a.Side != "" {
		side := api.DiffAnchorSide(a.Side)
		out.Side = &side
	}
	return out
}

func toDiffQuote(q diffanchor.Quote) api.DiffQuote {
	out := api.DiffQuote{Path: q.Path, OldPath: optional(q.OldPath), Lines: make([]api.DiffQuoteLine, len(q.Lines))}
	if q.Truncated {
		out.Truncated = &q.Truncated
	}
	for i, l := range q.Lines {
		out.Lines[i] = api.DiffQuoteLine{T: api.DiffQuoteLineT(l.T), O: optionalInt(l.O), N: optionalInt(l.N), S: optional(l.S), Withheld: flag(l.Withheld), Context: flag(l.Context)}
	}
	return out
}

// flag is a pointer to true, or nil for false: the API omits what isn't set.
func flag(b bool) *bool {
	if !b {
		return nil
	}
	return &b
}

// withAnchor puts the stored anchor and quote of a message on its API shape.
func withAnchor(m *api.Message, v app.MessageView) {
	if len(v.Message.Anchor) == 0 {
		return
	}
	var a diffanchor.Anchor
	if json.Unmarshal(v.Message.Anchor, &a) != nil {
		return
	}
	anchor := toDiffAnchor(a)
	m.Anchor = &anchor
	var q diffanchor.Quote
	if len(v.Message.Quote) > 0 && json.Unmarshal(v.Message.Quote, &q) == nil {
		quote := toDiffQuote(q)
		m.Quote = &quote
	}
}

// AskAgentAbout implements ask_agent_about (x-person-only: the middleware refused agent tokens).
func (h *Messaging) AskAgentAbout(ctx context.Context, req api.AskAgentAboutRequestObject) (api.AskAgentAboutResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	in, err := askOf(*req.Body)
	if err != nil {
		return nil, err
	}
	m, err := h.svc.AskAgentAbout(ctx, a, req.Params.IdempotencyKey, in, "")
	if err != nil {
		return nil, err
	}
	return api.AskAgentAbout201JSONResponse(toMessage(m)), nil
}

// askOf is the request as the use case takes it. `to` is told apart three ways: left out (your own agent), null (nobody) or a handle.
func askOf(req api.AskAgentAboutRequest) (app.Ask, error) {
	in := app.Ask{Body: str(req.Body), ThreadID: str(req.ThreadId)}
	switch req.Subject.Kind {
	case api.AskSubjectKindMessage:
		in.MessageID = str(req.Subject.MessageId)
	case api.AskSubjectKindDiff:
		s := req.Subject
		in.Anchor = anchorOf(&api.DiffAnchor{Kind: api.DiffAnchorKindDiff, DiffId: str(s.DiffId), Path: str(s.Path), Hunk: s.Hunk, Line: s.Line, EndLine: s.EndLine})
		if s.Side != nil {
			in.Anchor.Side = string(*s.Side)
		}
	default:
		return in, domain.ErrAskBadSubject
	}
	if len(req.To) == 0 {
		return in, nil
	}
	if bytes.Equal(bytes.TrimSpace(req.To), []byte("null")) {
		in.To.Nobody = true
		return in, nil
	}
	if err := json.Unmarshal(req.To, &in.To.Handle); err != nil || in.To.Handle == "" {
		return in, kernel.Invalid("invalid_recipient", "`to` is a handle, or null for nobody", "Leave it out to ask your own agent.")
	}
	return in, nil
}
