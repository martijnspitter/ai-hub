package app

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
)

// Ask is the command ask_agent_about (#444, docs/design/diff-view.md §6): one command for "ask my agent about this" and "comment on
// this". It posts an ordinary reply, so the write path is reply_to_thread's: the secret guard, the loop guard, the idempotency key, the
// events and the wakes. A line of a diff, a message and a search result all want the same thing: talk about this thing with my agent.
type Ask struct {
	// Subject is what the question is about: a message (MessageID) or a place in a diff (Anchor).
	MessageID string
	Anchor    *diffanchor.Anchor
	// Body is the question; empty means domain.DefaultPrompt (not for a plain comment).
	Body string
	// ThreadID is where to post (any message in the thread); empty means the subject's own thread.
	ThreadID string
	// To is who to ask: AskOwnAgent (the zero value), a handle, or AskNobody for a plain comment.
	To AskTo
}

// AskTo is who a question is for.
type AskTo struct {
	Nobody bool   // a plain comment: nobody is mentioned
	Handle string // whoever this names; empty: the asker's own agent
}

// AskAgentAbout posts the question as a reply in the subject's thread (or the thread asked for), mentioning who is asked, with the
// subject's anchor and quote. a is a person: only they have an agent of their own to ask, and the edge refuses agent tokens
// (x-person-only), so an agent answers at a line with reply_to_thread and an anchor.
func (s *Service) AskAgentAbout(ctx context.Context, a auth.Actor, idemKey string, in Ask, trigger string) (MessageView, error) {
	// The thread asked for first: one the asker can't read is an unknown one before anything else is looked at (ADR-0007).
	var thread string
	if in.ThreadID != "" {
		var err error
		if thread, _, err = s.ThreadPlace(ctx, a, in.ThreadID); err != nil {
			return MessageView{}, err
		}
	}
	at, subjectThread, about, err := s.askSubject(ctx, a, in)
	if err != nil {
		return MessageView{}, err
	}
	if thread == "" {
		thread = subjectThread
	}
	handle, err := s.askRecipient(ctx, a, in.To)
	if err != nil {
		return MessageView{}, err
	}
	body, err := domain.AskBody(domain.Asked{Handle: handle, Question: in.Body, About: about})
	if err != nil {
		return MessageView{}, err
	}
	extra := []string{"subject:" + in.MessageID, "to:" + handle}
	if at != nil {
		extra = append(extra, anchorExtra(&at.Anchor)...)
	}
	return s.reply(ctx, a, "ask_agent_about", idemKey, thread, body, nil, trigger, "", at, extra)
}

// askSubject resolves what the question is about: the anchor checked against its diff and its quote, the thread the subject is in, and for
// a message the text to quote. A message that is itself anchored passes its anchor on, when the asker may read that diff too.
func (s *Service) askSubject(ctx context.Context, a auth.Actor, in Ask) (at *Anchored, thread string, about *domain.Quoted, err error) {
	switch {
	case in.Anchor != nil && in.MessageID == "":
		at, err = s.resolveAnchor(ctx, a, in.Anchor)
		if err != nil {
			return nil, "", nil, err
		}
		return at, at.ThreadID, nil, nil
	case in.MessageID != "" && in.Anchor == nil:
		thread, _, err = s.ThreadPlace(ctx, a, in.MessageID)
		if err != nil {
			return nil, "", nil, err
		}
		v, err := s.Message(ctx, in.MessageID)
		if err != nil || v.Message.DeletedAt != nil {
			return nil, "", nil, domain.ErrThreadNotFound
		}
		about = &domain.Quoted{Author: v.Author.DisplayName, ID: v.Message.ID, Text: v.Message.Body}
		return s.inheritedAnchor(ctx, a, v), thread, about, nil
	}
	return nil, "", nil, domain.ErrAskBadSubject
}

// inheritedAnchor is the anchor of an anchored message, checked again for the asker, or nil when it has none or the asker can't read its
// diff (the question then quotes the message's text alone).
func (s *Service) inheritedAnchor(ctx context.Context, a auth.Actor, v MessageView) *Anchored {
	if len(v.Message.Anchor) == 0 {
		return nil
	}
	var anchor diffanchor.Anchor
	if json.Unmarshal(v.Message.Anchor, &anchor) != nil {
		return nil
	}
	at, err := s.resolveAnchor(ctx, a, &anchor)
	if err != nil {
		return nil
	}
	return at
}

// askRecipient is the handle the question mentions: the asker's own agent (their handle and /agent), whoever `to` names, or none.
func (s *Service) askRecipient(ctx context.Context, a auth.Actor, to AskTo) (string, error) {
	if to.Nobody {
		return "", nil
	}
	handle := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(to.Handle), "@"))
	if handle == "" {
		profiles, err := s.directory.Profiles(ctx, []string{a.ID})
		if err != nil {
			return "", err
		}
		p, ok := profiles[a.ID]
		if !ok || p.Kind != "user" {
			return "", domain.ErrAskNoAgent
		}
		handle = strings.ToLower(p.Handle) + "/agent"
	}
	found, err := s.directory.ProfilesByHandle(ctx, []string{handle})
	if err != nil {
		return "", err
	}
	if _, ok := found[handle]; !ok {
		return "", domain.ErrAskUnknownRecipient
	}
	return handle, nil
}
