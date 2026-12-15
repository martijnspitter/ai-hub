package domain

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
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
			p:    Posted{AuthorID: anna, Mentions: []string{bob, anna, carol}, ThreadAuthors: []string{anna}},
			want: []Recipient{{bob, KindMention}, {carol, KindMention}},
		},
		{
			name: "a person's own agent mentioning them pings them",
			p:    Posted{AuthorID: annaAgent, Mentions: []string{anna}, ThreadAuthors: []string{annaAgent}},
			want: []Recipient{{anna, KindMention}},
		},
		{
			name: "direct conversation: every participant except the author, the author's owner included",
			p: Posted{
				AuthorID: annaAgent, Direct: true,
				Participants: []string{anna, bob, carol}, ThreadAuthors: []string{annaAgent},
			},
			want: []Recipient{{anna, KindDM}, {bob, KindDM}, {carol, KindDM}},
		},
		{
			name: "talking to your own agent: the owner's direct message pings their agent",
			p: Posted{
				AuthorID: anna, Direct: true, Participants: []string{anna, annaAgent}, ThreadAuthors: []string{anna},
			},
			want: []Recipient{{annaAgent, KindDM}},
		},
		{
			name: "talking to your own agent: the agent's answer pings its owner",
			p: Posted{
				AuthorID: annaAgent, Direct: true, Participants: []string{anna, annaAgent}, ThreadAuthors: []string{anna, annaAgent},
			},
			want: []Recipient{{anna, KindDM}},
		},
		{
			name: "silent participant: a direct message to Bob doesn't ping Bob's agent",
			p: Posted{
				AuthorID: anna, Direct: true, Participants: []string{anna, bob}, ThreadAuthors: []string{anna},
			},
			want: []Recipient{{bob, KindDM}},
		},
		{
			name: "reply: the agent's answer in a thread its owner started reaches the owner",
			p:    Posted{AuthorID: annaAgent, ThreadAuthors: []string{anna, annaAgent}},
			want: []Recipient{{anna, KindReply}},
		},
		{
			name: "reply: everyone who has posted in the thread",
			p: Posted{
				AuthorID: carol, ThreadAuthors: []string{annaAgent, bob, carol},
			},
			want: []Recipient{{annaAgent, KindReply}, {bob, KindReply}},
		},
		{
			name: "precedence mention > dm > reply, one item per recipient",
			p: Posted{
				AuthorID: anna, Mentions: []string{carol}, Direct: true,
				Participants: []string{anna, bob, carol}, ThreadAuthors: []string{bob, carol, anna},
			},
			want: []Recipient{{carol, KindMention}, {bob, KindDM}},
		},
		{
			name: "silent participant: a message to a person doesn't ping their agent",
			p: Posted{
				AuthorID: carol, Mentions: []string{bob}, Direct: true,
				Participants: []string{carol, bob}, ThreadAuthors: []string{carol},
			},
			want: []Recipient{{bob, KindMention}},
		},
		{
			name: "silent participant: a message to an agent doesn't ping its owner",
			p: Posted{
				AuthorID: carol, Mentions: []string{bobAgent}, ThreadAuthors: []string{bobAgent, carol},
			},
			want: []Recipient{{bobAgent, KindMention}},
		},
		{
			name: "precedence ask > mention: the people an ask's question asks get an ask item",
			p: Posted{
				AuthorID: annaAgent, Asked: []string{anna, bob}, Mentions: []string{anna, bob, carol}, Direct: true,
				Participants: []string{anna, annaAgent, bob, carol}, ThreadAuthors: []string{annaAgent},
			},
			want: []Recipient{{anna, KindAsk}, {bob, KindAsk}, {carol, KindMention}},
		},
		{
			name: "a notice from the hub reaches only whom it mentions, never the agents taking part",
			p: Posted{
				AuthorID: "system", Notice: true, Mentions: []string{bob}, Direct: true,
				Participants: []string{annaAgent, bob}, ThreadAuthors: []string{bob, annaAgent},
			},
			want: []Recipient{{bob, KindMention}},
		},
		{
			name: "a channel message nobody is addressed in pings nobody",
			p:    Posted{AuthorID: anna, ThreadAuthors: []string{anna}},
		},
		{
			name: "deactivated people and agents get nothing, however they are addressed",
			p: Posted{
				AuthorID: anna, Mentions: []string{bobAgent, carol}, Direct: true, Participants: []string{anna, bob, carol},
				ThreadAuthors: []string{bobAgent, anna}, Deactivated: map[string]bool{bob: true, bobAgent: true},
			},
			want: []Recipient{{carol, KindMention}},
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
		it.State, it.LeaseExpiresAt = StateDelivered, ev.LeaseExpiresAt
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
	now       = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	created   = ItemCreated{ItemID: item, RecipientID: bobAgent, Kind: KindMention, MessageID: "msg_1", ThreadID: "msg_1", SpaceID: "spc_dev"}
	delivered = ItemDelivered{ItemID: item, RecipientID: bobAgent, LeaseExpiresAt: now.Add(DeliveryLease)}
	acked     = ItemAcked{ItemID: item, RecipientID: bobAgent}
	done      = ItemDone{ItemID: item, RecipientID: bobAgent}
	dismissed = ItemDismissed{ItemID: item, RecipientID: bobAgent}
)

func as(actorID string, decide func(Item, string) ([]kernel.Event, error)) func(Item) ([]kernel.Event, error) {
	return func(it Item) ([]kernel.Event, error) { return decide(it, actorID) }
}

// deliverAt is Deliver at a moment.
func deliverAt(at time.Time) func(Item, string) ([]kernel.Event, error) {
	return func(it Item, actorID string) ([]kernel.Event, error) { return Deliver(it, actorID, at) }
}

func TestItemLifecycle(t *testing.T) {
	kerneltest.Given(t, Item{}, apply, created).When(as(bobAgent, deliverAt(now))).Then(delivered)
	kerneltest.Given(t, Item{}, apply, created, delivered).When(as(bobAgent, Ack)).Then(acked)
	kerneltest.Given(t, Item{}, apply, created, delivered, acked).When(as(bobAgent, Complete)).Then(done)
	kerneltest.Given(t, Item{}, apply, created, delivered).When(as(bobAgent, Dismiss)).Then(dismissed)
	// An item can be acked or completed without being delivered first (e.g. from `hub inbox`).
	kerneltest.Given(t, Item{}, apply, created).When(as(bobAgent, Ack)).Then(acked)
	kerneltest.Given(t, Item{}, apply, created).When(as(bobAgent, Complete)).Then(done)
}

func TestItemTransitionsAreIdempotent(t *testing.T) {
	// While its lease lasts, a delivered item isn't delivered again: a second poller doesn't get it.
	kerneltest.Given(t, Item{}, apply, created, delivered).When(as(bobAgent, deliverAt(now.Add(DeliveryLease-time.Second)))).ThenNothing()
	kerneltest.Given(t, Item{}, apply, created, acked).When(as(bobAgent, deliverAt(now))).ThenNothing()
	kerneltest.Given(t, Item{}, apply, created, acked).When(as(bobAgent, Ack)).ThenNothing()
	for _, final := range []kernel.Event{done, dismissed} {
		for _, decide := range []func(Item, string) ([]kernel.Event, error){deliverAt(now), Ack, Complete, Dismiss} {
			kerneltest.Given(t, Item{}, apply, created, final).When(as(bobAgent, decide)).ThenNothing()
		}
	}
}

func TestAnUnackedItemIsDeliveredAgainOnceItsLeaseExpires(t *testing.T) {
	// The taker never acked it (it crashed, or the response got lost): the item is handed out again, under a new lease.
	later := now.Add(DeliveryLease)
	kerneltest.Given(t, Item{}, apply, created, delivered).When(as(bobAgent, deliverAt(later))).
		Then(ItemDelivered{ItemID: item, RecipientID: bobAgent, LeaseExpiresAt: later.Add(DeliveryLease)})
	// An acked item is taken for good.
	kerneltest.Given(t, Item{}, apply, created, delivered, acked).When(as(bobAgent, deliverAt(later))).ThenNothing()
}

func TestVersion1DeliveriesUpcastToAnExpiredLease(t *testing.T) {
	v2, err := UpcastItemDeliveredV1(json.RawMessage(`{"item_id":"inb_1","recipient_id":"agt_bob"}`))
	if err != nil {
		t.Fatal(err)
	}
	var got ItemDelivered
	if err := json.Unmarshal(v2, &got); err != nil {
		t.Fatal(err)
	}
	if want := (ItemDelivered{ItemID: item, RecipientID: bobAgent}); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if it := (Item{Exists: true, ID: item, RecipientID: bobAgent, State: StateDelivered, LeaseExpiresAt: got.LeaseExpiresAt}); !it.Deliverable(now) {
		t.Fatal("an item a version 1 delivery left in delivered is deliverable again")
	}
}

func TestItemsBelongToTheirRecipientOnly(t *testing.T) {
	// Bob himself can't take his agent's item: a person and their agent each have their own inbox.
	for _, decide := range []func(Item, string) ([]kernel.Event, error){deliverAt(now), Ack, Complete, Dismiss} {
		kerneltest.Given(t, Item{}, apply, created).When(as(bob, decide)).ThenError("inbox_item_not_found")
		kerneltest.Given(t, Item{}, apply).When(as(bobAgent, decide)).ThenError("inbox_item_not_found")
	}
}

func TestADeletedMessagesItemsAreDismissed(t *testing.T) {
	dismiss := func(it Item) ([]kernel.Event, error) { return DismissDeleted(it), nil }
	for _, open := range [][]kernel.Event{{created}, {created, delivered}, {created, delivered, acked}} {
		kerneltest.Given(t, Item{}, apply, open...).When(dismiss).Then(dismissed)
	}
	kerneltest.Given(t, Item{}, apply, created, done).When(dismiss).ThenNothing()
	kerneltest.Given(t, Item{}, apply, created, dismissed).When(dismiss).ThenNothing()
}

func TestMarkThreadRead(t *testing.T) {
	open := func(id, kind, thread, recipient string, seq int64, state string) ReadItem {
		return ReadItem{Item: Item{Exists: true, ID: id, RecipientID: recipient, State: state}, Kind: kind, ThreadID: thread, MessageSeq: seq}
	}
	doneOf := func(id, recipient string) kernel.Event { return ItemDone{ItemID: id, RecipientID: recipient} }
	items := []ReadItem{
		open("inb_a", KindMention, "msg_t", bob, 10, StatePending),
		open("inb_b", KindDM, "msg_t", bob, 11, StateDelivered),
		open("inb_c", KindReply, "msg_t", bob, 12, StateAcked),
		open("inb_follow", KindFollow, "msg_t", bob, 11, StatePending),      // reading what you follow is seeing it (#295)
		open("inb_ask", KindAsk, "msg_t", bob, 10, StatePending),            // an ask needs an answer
		open("inb_other", KindMention, "msg_other", bob, 10, StatePending),  // another thread
		open("inb_late", KindReply, "msg_t", bob, 13, StatePending),         // arrived after what was read
		open("inb_agent", KindMention, "msg_t", bobAgent, 10, StatePending), // somebody else's (ADR-0027)
		open("inb_done", KindMention, "msg_t", bob, 10, StateDone),
		open("inb_dismissed", KindMention, "msg_t", bob, 10, StateDismissed),
	}
	got := MarkThreadRead(items, bob, "msg_t", 12)
	want := []kernel.Event{doneOf("inb_a", bob), doneOf("inb_b", bob), doneOf("inb_c", bob), doneOf("inb_follow", bob)}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	// The agent reading never clears its owner's items, and an item of a message not yet known stays too.
	if got := MarkThreadRead(items[:3], bobAgent, "msg_t", 99); len(got) != 0 {
		t.Fatalf("an actor completed somebody else's items: %+v", got)
	}
	if got := MarkThreadRead(items[:3], bob, "msg_t", 0); len(got) != 0 {
		t.Fatalf("up to seq 0 completes nothing, got %+v", got)
	}
}

func TestConfusedRecipient(t *testing.T) {
	cases := []struct {
		name                       string
		reactor, author, owner     string
		deactivated, alreadyOpened bool
		want                       string
	}{
		{"someone else's ❓ on a personal agent's message tells its owner", bob, annaAgent, anna, false, false, anna},
		{"a message that isn't a personal agent's tells nobody", bob, carol, "", false, false, ""},
		{"the owner's own ❓ tells nobody", anna, annaAgent, anna, false, false, ""},
		{"the agent's ❓ on its own message tells nobody", annaAgent, annaAgent, anna, false, false, ""},
		{"a deactivated owner is not told", bob, annaAgent, anna, true, false, ""},
		{"a second ❓ joins the item that is still open", carol, annaAgent, anna, false, true, ""},
	}
	for _, c := range cases {
		if got := ConfusedRecipient(c.reactor, c.author, c.owner, c.deactivated, c.alreadyOpened); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// Closing a thread settles the closer's items, and their agent's when a person closes: never the owner's when an agent does,
// and never an ask, someone else's item, another thread's or a final one (#545).
func TestSettleOnClose(t *testing.T) {
	item := func(id, kind, thread, recipient, state string) ReadItem {
		return ReadItem{Item: Item{Exists: true, ID: id, RecipientID: recipient, State: state}, Kind: kind, ThreadID: thread}
	}
	items := []ReadItem{
		item("inb_a", KindMention, "msg_t", bob, StatePending),
		item("inb_b", KindDM, "msg_t", bobAgent, StateDelivered),
		item("inb_c", KindReply, "msg_t", bob, StateAcked),
		item("inb_follow", KindFollow, "msg_t", bobAgent, StatePending),
		item("inb_ask", KindAsk, "msg_t", bob, StatePending),
		item("inb_confused", KindConfused, "msg_t", bob, StatePending),
		item("inb_other", KindMention, "msg_other", bob, StatePending),
		item("inb_carol", KindMention, "msg_t", carol, StatePending),
		item("inb_done", KindMention, "msg_t", bob, StateDone),
		item("inb_dismissed", KindMention, "msg_t", bobAgent, StateDismissed),
	}
	ids := func(events []kernel.Event) []string {
		var out []string
		for _, e := range events {
			out = append(out, e.(ItemDone).ItemID)
		}
		return out
	}
	person := ClearedByClosing(bob, []string{bob, bobAgent})
	if got, want := ids(SettleOnClose(items, person, "msg_t")), []string{"inb_a", "inb_b", "inb_c", "inb_follow"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("a person closing: got %v, want %v", got, want)
	}
	agent := ClearedByClosing(bobAgent, []string{bob, bobAgent})
	if got, want := ids(SettleOnClose(items, agent, "msg_t")), []string{"inb_b", "inb_follow"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("an agent closing clears only its own (ADR-0027): got %v, want %v", got, want)
	}
	if got := ClearedByClosing(carol, []string{carol}); !reflect.DeepEqual(got, []string{carol}) {
		t.Fatalf("a person without an agent: %v", got)
	}
}

// A scheduled message that was not posted tells its author and nobody else (#309).
func TestScheduleFailedRecipient(t *testing.T) {
	cases := []struct {
		name                     string
		author                   string
		deactivated, alreadyTold bool
		want                     string
	}{
		{"the author is told", anna, false, false, anna},
		{"their agent's message tells the agent, not its owner", annaAgent, false, false, annaAgent},
		{"a deactivated author is not told", anna, true, false, ""},
		{"a failure seen again (a replay) makes no second item", anna, false, true, ""},
		{"an unknown author tells nobody", "", false, false, ""},
	}
	for _, c := range cases {
		if got := ScheduleFailedRecipient(c.author, c.deactivated, c.alreadyTold); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// Cancelling the scheduled message resolves the author's open items for it, and leaves the final ones as they are.
func TestSettleScheduled(t *testing.T) {
	items := []Item{
		{Exists: true, ID: "inb_a", RecipientID: anna, State: StatePending},
		{Exists: true, ID: "inb_b", RecipientID: anna, State: StateDelivered},
		{Exists: true, ID: "inb_c", RecipientID: anna, State: StateAcked},
		{Exists: true, ID: "inb_done", RecipientID: anna, State: StateDone},
		{Exists: true, ID: "inb_dismissed", RecipientID: anna, State: StateDismissed},
	}
	var got []string
	for _, e := range SettleScheduled(items) {
		done, ok := e.(ItemDone)
		if !ok || done.RecipientID != anna {
			t.Fatalf("an event that is not the author's item done: %#v", e)
		}
		got = append(got, done.ItemID)
	}
	if want := []string{"inb_a", "inb_b", "inb_c"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := SettleScheduled(nil); got != nil {
		t.Fatalf("nothing to settle: %v", got)
	}
}
