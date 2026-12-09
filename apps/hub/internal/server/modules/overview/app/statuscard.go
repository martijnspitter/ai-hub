package app

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// StatusCard is the Overview as a status@1 card (deprecated, #548): for the clients that read the Overview's `status`
// field or a work overview's thread status, until they read the Overview itself.
func (s Summary) StatusCard() cards.StatusV1 {
	card := cards.StatusV1{Title: "Overview", State: "working", Goal: s.Goal}
	if s.Goal != "" {
		card.Title = s.Goal
	}
	switch s.Status {
	case domain.StatusBlocked:
		card.State = "blocked"
	case domain.StatusDone:
		card.State = "done"
	}
	for _, d := range s.Decisions {
		card.Decisions = append(card.Decisions, cards.StatusV1Decision{Text: d.Text, MessageID: d.MessageID})
	}
	for _, p := range s.OpenPoints {
		pt := cards.StatusV1OpenPoint{Text: p.Text, State: p.State}
		if p.Owner != nil {
			pt.Owner = &cards.HandoffV1Actor{ID: p.Owner.ID, Handle: p.Owner.Handle, DisplayName: p.Owner.DisplayName}
		}
		card.OpenPoints = append(card.OpenPoints, pt)
	}
	for _, st := range s.Steps {
		card.Steps = append(card.Steps, cards.StatusV1Step{Title: st.Title, State: st.State})
	}
	return card
}

// StatusCards is the status card of each of these threads that has an Overview, for work overviews (`hub status`). It
// doesn't check visibility: callers ask only about threads the actor already sees through their own work.
func (s *Service) StatusCards(ctx context.Context, threadIDs []string) (map[string]cards.Card, error) {
	out := map[string]cards.Card{}
	if len(threadIDs) == 0 {
		return out, nil
	}
	rows, err := store.New(s.pool).OverviewsOf(ctx, threadIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		o, err := store.FromRow(row)
		if err != nil {
			return nil, err
		}
		sum := Summary{Status: o.Status, Goal: o.Goal, Decisions: o.Decisions, Steps: o.Steps}
		for _, p := range o.OpenPoints {
			sum.OpenPoints = append(sum.OpenPoints, OpenPoint{Text: p.Text, State: p.State})
		}
		data, err := json.Marshal(sum.StatusCard())
		if err != nil {
			return nil, err
		}
		out[row.ThreadID] = cards.Card{Type: "status", Version: 1, Data: data}
	}
	return out, nil
}

// TxStatusCards records the status@1 cards an agent posts as updates of the thread's Overview (messaging's
// StatusCards port). It has no state, so it can be wired before the event store exists.
type TxStatusCards struct{}

// Apply reads the Overview of the thread through tx and returns the events that apply each card in turn, authored by
// the card's agent like the message that carries it (the same transaction). A card that changes nothing records nothing.
func (TxStatusCards) Apply(ctx context.Context, tx pgx.Tx, actorID, threadID, scope string, cs []cards.Card) ([]eventstore.NewEvent, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "overview:"+threadID); err != nil {
		return nil, err
	}
	cur, err := store.Current(ctx, store.New(tx), threadID)
	if err != nil {
		return nil, err
	}
	var out []eventstore.NewEvent
	for _, c := range cs {
		var card cards.StatusV1
		if json.Unmarshal(c.Data, &card) != nil {
			continue
		}
		for _, e := range domain.Legacy(cur, threadID, card, actorID) {
			u := e.(domain.OverviewUpdated)
			cur = domain.Apply(cur, u)
			out = append(out, eventstore.NewEvent{Subject: u.Subject(), Scope: scope, Data: u})
		}
	}
	return out, nil
}
