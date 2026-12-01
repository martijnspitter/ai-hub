package domain

import (
	"reflect"
	"testing"

	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/internal/platform/kernel/kerneltest"
)

const (
	anna      = "usr_anna"
	annaAgent = "agt_anna"
	bob       = "usr_bob"
	bobAgent  = "agt_bob"
	carol     = "usr_carol"
	item      = "inb_1"
)

func TestRecipients(t *testing.T) {
	cases := []struct {
		name string
		p    Posted
		want []Recipient
	}{
		{
			name: "mentioned actors, never the author",
			p:    Posted{AuthorID: anna, AuthorUnit: []string{anna, annaAgent}, Mentions: []string{bob, anna, carol}, ThreadAuthors: []string{anna}},
			want: []Recipient{{bob, KindMention}, {carol, KindMention}},
		},
		{
			name: "a person's own agent mentioning them pings them",
			p:    Posted{AuthorID: annaAgent, AuthorUnit: []string{anna, annaAgent}, Mentions: []string{anna}, ThreadAuthors: []string{annaAgent}},
			want: []Recipient{{anna, KindMention}},
		},
		{
			name: "direct conversation: every participant except the author's unit",
			p: Posted{
				AuthorID: annaAgent, AuthorUnit: []string{anna, annaAgent}, Direct: true,
				Participants: []string{anna, bob, carol}, ThreadAuthors: []string{annaAgent},
			},
			want: []Recipient{{bob, KindDM}, {carol, KindDM}},
		},
		{
			name: "reply: everyone who has posted in the thread",
			p: Posted{
				AuthorID: carol, AuthorUnit: []string{carol}, ThreadAuthors: []string{annaAgent, bob, carol},
			},
			want: []Recipient{{annaAgent, KindReply}, {bob, KindReply}},
		},
		{
			name: "precedence mention > dm > reply, one item per recipient",
			p: Posted{
				AuthorID: anna, AuthorUnit: []string{anna, annaAgent}, Mentions: []string{carol}, Direct: true,
				Participants: []string{anna, bob, carol}, ThreadAuthors: []string{bob, carol, anna},
			},
			want: []Recipient{{carol, KindMention}, {bob, KindDM}},
		},
		{
			name: "silent participant: a message to a person doesn't ping their agent",
			p: Posted{
				AuthorID: carol, AuthorUnit: []string{carol}, Mentions: []string{bob}, Direct: true,
				Participants: []string{carol, bob}, ThreadAuthors: []string{carol},
			},
			want: []Recipient{{bob, KindMention}},
		},
		{
			name: "silent participant: a message to an agent doesn't ping its owner",
			p: Posted{
				AuthorID: carol, AuthorUnit: []string{carol}, Mentions: []string{bobAgent}, ThreadAuthors: []string{bobAgent, carol},
			},
			want: []Recipient{{bobAgent, KindMention}},
		},
		{
			name: "a channel message nobody is addressed in pings nobody",
			p:    Posted{AuthorID: anna, AuthorUnit: []string{anna, annaAgent}, ThreadAuthors: []string{anna}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Recipients(tc.p); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// apply folds item events into the item's state.
func apply(it Item, e kernel.Event) Item {
	switch ev := e.(type) {
	case ItemCreated:
		return Item{Exists: true, ID: ev.ItemID, RecipientID: ev.RecipientID, State: StatePending}
	case ItemDelivered:
		it.State = StateDelivered
	case ItemAcked:
		it.State = StateAcked
	case ItemDone:
		it.State = StateDone
	case ItemDismissed:
		it.State = StateDismissed
	}
	return it
}

var (
	created   = ItemCreated{ItemID: item, RecipientID: bobAgent, Kind: KindMention, MessageID: "msg_1", ThreadID: "msg_1", SpaceID: "spc_dev"}
	delivered = ItemDelivered{ItemID: item, RecipientID: bobAgent}
	acked     = ItemAcked{ItemID: item, RecipientID: bobAgent}
	done      = ItemDone{ItemID: item, RecipientID: bobAgent}
	dismissed = ItemDismissed{ItemID: item, RecipientID: bobAgent}
)

func as(actorID string, decide func(Item, string) ([]kernel.Event, error)) func(Item) ([]kernel.Event, error) {
	return func(it Item) ([]kernel.Event, error) { return decide(it, actorID) }
}

func TestItemLifecycle(t *testing.T) {
	kerneltest.Given(t, Item{}, apply, created).When(as(bobAgent, Deliver)).Then(delivered)
	kerneltest.Given(t, Item{}, apply, created, delivered).When(as(bobAgent, Ack)).Then(acked)
	kerneltest.Given(t, Item{}, apply, created, delivered, acked).When(as(bobAgent, Complete)).Then(done)
	kerneltest.Given(t, Item{}, apply, created, delivered).When(as(bobAgent, Dismiss)).Then(dismissed)
	// An item can be acked or completed without being delivered first (e.g. from `hub inbox`).
	kerneltest.Given(t, Item{}, apply, created).When(as(bobAgent, Ack)).Then(acked)
	kerneltest.Given(t, Item{}, apply, created).When(as(bobAgent, Complete)).Then(done)
}

func TestItemTransitionsAreIdempotent(t *testing.T) {
	// Only pending items are delivered: a second poller never gets an item again.
	kerneltest.Given(t, Item{}, apply, created, delivered).When(as(bobAgent, Deliver)).ThenNothing()
	kerneltest.Given(t, Item{}, apply, created, acked).When(as(bobAgent, Deliver)).ThenNothing()
	kerneltest.Given(t, Item{}, apply, created, acked).When(as(bobAgent, Ack)).ThenNothing()
	for _, final := range []kernel.Event{done, dismissed} {
		for _, decide := range []func(Item, string) ([]kernel.Event, error){Deliver, Ack, Complete, Dismiss} {
			kerneltest.Given(t, Item{}, apply, created, final).When(as(bobAgent, decide)).ThenNothing()
		}
	}
}

func TestItemsBelongToTheirRecipientOnly(t *testing.T) {
	// Bob himself can't take his agent's item: a person and their agent each have their own inbox.
	for _, decide := range []func(Item, string) ([]kernel.Event, error){Deliver, Ack, Complete, Dismiss} {
		kerneltest.Given(t, Item{}, apply, created).When(as(bob, decide)).ThenError("inbox_item_not_found")
		kerneltest.Given(t, Item{}, apply).When(as(bobAgent, decide)).ThenError("inbox_item_not_found")
	}
}
