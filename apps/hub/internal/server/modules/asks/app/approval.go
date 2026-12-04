package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/asks/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// openCard is the approval card (#90) of a new ask, as the hub attaches it to its question; none for asks without
// one. profiles resolve the asker and the people asked.
func openCard(n domain.NewAsk, profiles map[string]auth.Profile) ([]cards.Card, error) {
	askedFor := make([]cards.ApprovalV1Actor, len(n.AskedFor))
	for i, id := range n.AskedFor {
		askedFor[i] = cardActor(profiles[id])
	}
	card, ok, err := domain.ApprovalCard(domain.ApprovalFacts{
		AskID: n.ID, Kind: n.Kind, State: domain.StateOpen, Consequence: n.Consequence, Irreversible: n.Irreversible,
		Options: n.Options, AskedBy: cardActor(profiles[n.AskedBy]), AskedFor: askedFor, ExpiresAt: n.ExpiresAt,
	})
	if err != nil || !ok {
		return nil, err
	}
	return []cards.Card{card}, nil
}

// approvalFacts are what an ask's approval card shows: the ask as locked in the command (row) and the people its
// view resolved before it.
func approvalFacts(view AskView, row store.Ask) domain.ApprovalFacts {
	askedFor := make([]cards.ApprovalV1Actor, len(view.AskedFor))
	for i, p := range view.AskedFor {
		askedFor[i] = cardActor(p)
	}
	return domain.ApprovalFacts{
		AskID: row.ID, Kind: row.Kind, State: row.State, Consequence: row.Consequence, Irreversible: row.Irreversible,
		Options: row.Options, AskedBy: cardActor(view.AskedBy), AskedFor: askedFor, ExpiresAt: row.ExpiresAt,
	}
}

// updateCard updates the approval card on the ask's question to facts, in the command's transaction: the hub's
// update, not an edit by the question's author (messaging's message.card_updated).
func (s *Service) updateCard(ctx context.Context, tx pgx.Tx, messageID string, facts domain.ApprovalFacts) ([]eventstore.NewEvent, error) {
	card, ok, err := domain.ApprovalCard(facts)
	if err != nil || !ok {
		return nil, err
	}
	return s.Threads.UpdateHubCard(ctx, tx, messageID, card)
}

func cardActor(p auth.Profile) cards.ApprovalV1Actor {
	return cards.ApprovalV1Actor{ID: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
}
