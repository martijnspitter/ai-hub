package app

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

// ThreadSummary is what a work overview shows of a thread: its first line, where it is, and its latest status card.
type ThreadSummary struct {
	Title       string // the root message's first line, shortened; empty once it is deleted
	ChannelID   string // the space (spc_…)
	ChannelName string // empty for direct conversations
	Kind        string // "channel", "direct" or "swarm"
	Archived    bool   // the thread is archived (#287): work overviews leave it out
	Status      *cards.Card
}

const maxSummaryTitle = 120

// ThreadSummaries summarises these threads, keyed by thread id, skipping unknown ids. It doesn't check visibility:
// callers ask only about threads the actor already sees through their own work.
func (s *Service) ThreadSummaries(ctx context.Context, threadIDs []string) (map[string]ThreadSummary, error) {
	out := map[string]ThreadSummary{}
	if len(threadIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.ThreadSummaries(ctx, threadIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		sum := ThreadSummary{ChannelID: r.SpaceID, Kind: r.Kind, Archived: r.State == domain.ThreadArchivedState}
		if r.Name != nil {
			sum.ChannelName = *r.Name
		}
		if r.DeletedAt == nil {
			sum.Title = firstLine(r.Body)
		}
		out[r.ThreadID] = sum
	}
	latest, err := s.q.LatestStatusCards(ctx, threadIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range latest {
		var all []cards.Card
		if err := json.Unmarshal(r.Cards, &all); err != nil {
			return nil, err
		}
		for _, c := range all {
			if c.Type == "status" {
				if sum, ok := out[r.ThreadID]; ok {
					sum.Status = &c
					out[r.ThreadID] = sum
				}
			}
		}
	}
	return out, nil
}

func firstLine(body string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	line = strings.TrimSpace(line)
	if utf8.RuneCountInString(line) > maxSummaryTitle {
		line = string([]rune(line)[:maxSummaryTitle-1]) + "…"
	}
	return line
}
