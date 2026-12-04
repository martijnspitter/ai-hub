package domain

import (
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// anna is Anna on her first day: signed in, her agent and their direct conversation exist.
func anna(admin bool) Progress {
	return Progress{UserID: "usr_anna", Admin: admin, JoinedAt: t0}.
		Apply(AgentRegistered{AgentID: "agt_anna"}).
		Apply(DirectCreated{SpaceID: "spc_dm", Participants: []string{"agt_anna", "usr_anna"}})
}

func doneKeys(c Checklist) []string {
	var out []string
	for _, it := range c.Items {
		if it.Done {
			out = append(out, it.Key)
		}
	}
	return out
}

func keys(c Checklist) []string {
	out := make([]string, len(c.Items))
	for i, it := range c.Items {
		out[i] = it.Key
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestEachItemTicksFromItsFact(t *testing.T) {
	tests := []struct {
		name string
		fact any
		ctx  Context
		want []string
	}{
		{"nothing yet: only signing in", nil, Context{}, []string{"signed_in"}},
		{"hub login (a CLI token)", nil, Context{CLISignedIn: true}, []string{"signed_in", "hub_login"}},
		{"a runner", RunnerRegistered{At: t0}, Context{}, []string{"signed_in", "runner"}},
		{"a first message", MessagePosted{SpaceID: "spc_dm", AuthorID: "usr_anna", At: t0}, Context{}, []string{"signed_in", "first_message"}},
		{"a profile", ProfileUpdated{At: t0}, Context{}, []string{"signed_in", "profile"}},
		{"a channel", ChannelJoined{At: t0}, Context{}, []string{"signed_in", "channel"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := anna(false)
			if tc.fact != nil {
				p = p.Apply(tc.fact)
			}
			if got := doneKeys(Build(p, tc.ctx)); !equal(got, tc.want) {
				t.Fatalf("done = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestTheAnswerIsTheAgentsReplyToTheFirstMessage(t *testing.T) {
	agent := MessagePosted{SpaceID: "spc_dm", AuthorID: "agt_anna", At: t0.Add(time.Minute)}
	person := MessagePosted{SpaceID: "spc_dm", AuthorID: "usr_anna", At: t0}

	// A greeting before the person said anything isn't an answer.
	if p := anna(false).Apply(agent); p.FirstAnswerAt != nil {
		t.Fatalf("the agent speaking first ticked the answer: %+v", p)
	}
	p := anna(false).Apply(person).Apply(agent)
	if p.FirstAnswerAt == nil || !p.FirstAnswerAt.Equal(t0.Add(time.Minute)) {
		t.Fatalf("the reply didn't tick: %+v", p)
	}
	// Messages elsewhere (a channel, someone else's conversation, another author) tick nothing.
	for _, m := range []MessagePosted{
		{SpaceID: "spc_channel", AuthorID: "usr_anna", At: t0},
		{SpaceID: "spc_dm", AuthorID: "usr_bob", At: t0},
	} {
		if p := anna(false).Apply(m); p.FirstMessageAt != nil || p.FirstAnswerAt != nil {
			t.Fatalf("%+v ticked: %+v", m, p)
		}
	}
	// Only the first occurrence counts.
	later := p.Apply(MessagePosted{SpaceID: "spc_dm", AuthorID: "usr_anna", At: t0.Add(time.Hour)})
	if !later.FirstMessageAt.Equal(t0) {
		t.Fatalf("the time moved: %v", later.FirstMessageAt)
	}
}

func TestADirectConversationOfAnotherPairIsNotTheAgents(t *testing.T) {
	p := Progress{UserID: "usr_anna", JoinedAt: t0}.
		Apply(AgentRegistered{AgentID: "agt_anna"}).
		Apply(DirectCreated{SpaceID: "spc_bob", Participants: []string{"usr_anna", "usr_bob"}})
	if p.SpaceID != "" {
		t.Fatalf("a conversation with Bob became the agent's: %q", p.SpaceID)
	}
}

func TestAdminItemsOnlyForAdmins(t *testing.T) {
	member := Build(anna(false), Context{People: 3})
	admin := Build(anna(true), Context{People: 1})
	for _, k := range keys(member) {
		if k == ItemInvite {
			t.Fatalf("a member sees the admin item: %v", keys(member))
		}
	}
	last := admin.Items[len(admin.Items)-1]
	if last.Key != ItemInvite || last.Done || last.Required {
		t.Fatalf("admin item: %+v", last)
	}
	// Someone joining ticks it.
	if got := Build(anna(true), Context{People: 2}); !got.Items[len(got.Items)-1].Done {
		t.Fatalf("a second person joined, invite still open: %+v", got.Items)
	}
	// A person made admin later sees it from then on.
	if got := Build(anna(false).Apply(RoleChanged{Admin: true}), Context{People: 1}); got.Items[len(got.Items)-1].Key != ItemInvite {
		t.Fatalf("promoted: %v", keys(got))
	}
}

func TestTheChecklistIsGoneWhenTheRequiredItemsAreDoneOrItIsDismissed(t *testing.T) {
	p := anna(true)
	if c := Build(p, Context{}); !c.Visible || c.Done || c.Dismissed {
		t.Fatalf("day one: %+v", c)
	}
	finished := p.Apply(RunnerRegistered{At: t0}).
		Apply(MessagePosted{SpaceID: "spc_dm", AuthorID: "usr_anna", At: t0}).
		Apply(MessagePosted{SpaceID: "spc_dm", AuthorID: "agt_anna", At: t0})
	if c := Build(finished, Context{CLISignedIn: true}); !c.Done || c.Visible {
		t.Fatalf("everything required done, optional items open: %+v", c)
	}
	// Optional items don't hold it back, and missing required ones do.
	if c := Build(finished, Context{}); c.Done || !c.Visible {
		t.Fatalf("no CLI login yet: %+v", c)
	}
	// Dismissed: hidden whatever is open, the items stay readable.
	if c := Build(p.Apply(DismissedAt{At: t0}), Context{}); c.Visible || !c.Dismissed || c.Done || len(c.Items) == 0 {
		t.Fatalf("dismissed: %+v", c)
	}
}

func applyEvent(p Progress, e kernel.Event) Progress {
	if _, ok := e.(Dismissed); ok {
		return p.Apply(DismissedAt{At: t0})
	}
	return p
}

func TestDismissing(t *testing.T) {
	kerneltest.Given(t, anna(false), applyEvent).When(Dismiss).Then(Dismissed{UserID: "usr_anna"})
	kerneltest.Given(t, anna(false), applyEvent, Dismissed{UserID: "usr_anna"}).When(Dismiss).ThenNothing()
}
