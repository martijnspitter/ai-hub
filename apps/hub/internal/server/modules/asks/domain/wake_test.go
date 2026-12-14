package domain

import (
	"slices"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

var annasAgent = Wakee{AgentID: annaAgent, OwnerID: anna}

func TestEvaluate(t *testing.T) {
	defaults := DefaultPolicy()
	auto := Policy{AnyoneMayWake: true, WakeTalk: WakeAuto, WakeWork: WakeAskOwner}
	onlyBob := Policy{AllowedSenders: []string{bob}, WakeTalk: WakeAskOwner, WakeWork: WakeAskOwner}
	noWork := Policy{AnyoneMayWake: true, WakeTalk: WakeAskOwner, WakeWork: WakeDeny}
	for _, tc := range []struct {
		name   string
		policy Policy
		agent  Wakee
		author string
		mode   string
		want   Outcome
	}{
		{"defaults: someone else's message asks the owner, for talk", defaults, annasAgent, bob, ModeTalk, Outcome{WakeAskOwner, ReasonPolicy}},
		{"defaults: … and for work", defaults, annasAgent, bobAgent, ModeWork, Outcome{WakeAskOwner, ReasonPolicy}},
		{"#68: the owner's own message wakes their agent without asking", defaults, annasAgent, anna, ModeTalk, Outcome{WakeAuto, ReasonOwnTrigger}},
		{"#68: … for work too", defaults, annasAgent, anna, ModeWork, Outcome{WakeAuto, ReasonOwnTrigger}},
		{"#68: so does the agent's own message", defaults, annasAgent, annaAgent, ModeWork, Outcome{WakeAuto, ReasonOwnTrigger}},
		{"#68: another person's agent is not the owner", defaults, annasAgent, bobAgent, ModeTalk, Outcome{WakeAskOwner, ReasonPolicy}},
		{"auto skips the ask", auto, annasAgent, bob, ModeTalk, Outcome{WakeAuto, ReasonPolicy}},
		{"auto is per mode", auto, annasAgent, bob, ModeWork, Outcome{WakeAskOwner, ReasonPolicy}},
		{"deny denies", noWork, annasAgent, bob, ModeWork, Outcome{WakeDeny, ReasonPolicy}},
		{"deny denies the owner too: they chose it", noWork, annasAgent, anna, ModeWork, Outcome{WakeDeny, ReasonPolicy}},
		{"listed senders may", onlyBob, annasAgent, bob, ModeTalk, Outcome{WakeAskOwner, ReasonPolicy}},
		{"others may not", onlyBob, annasAgent, carol, ModeTalk, Outcome{WakeDeny, ReasonSenderNotAllowed}},
		{"the owner always may", onlyBob, annasAgent, anna, ModeTalk, Outcome{WakeAuto, ReasonOwnTrigger}},
		{"no owner to ask", defaults, Wakee{AgentID: "agt_reviewer"}, bob, ModeTalk, Outcome{WakeDeny, ReasonNoOwner}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Evaluate(tc.policy, tc.agent, tc.author, tc.mode); got != tc.want {
				t.Fatalf("Evaluate = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func applyPolicy(p Policy, e kernel.Event) Policy {
	if ev, ok := e.(PolicyChanged); ok {
		return Policy{
			AnyoneMayWake: ev.AnyoneMayWake, AllowedSenders: ev.AllowedSenders, WakeTalk: ev.WakeTalk, WakeWork: ev.WakeWork,
			AwayCover: ev.AwayCover, MaxAgentHops: ev.MaxAgentHops, AgentThreadBudget: ev.AgentThreadBudget,
		}
	}
	return p
}

func change(c PolicyChange) func(Policy) ([]kernel.Event, error) {
	return func(p Policy) ([]kernel.Event, error) {
		events, _, err := ChangePolicy(annaAgent, p, c)
		return events, err
	}
}

func TestChangePolicy(t *testing.T) {
	auto, no, yes := WakeAuto, false, true
	t.Run("from the defaults", func(t *testing.T) {
		kerneltest.Given(t, DefaultPolicy(), applyPolicy).When(change(PolicyChange{WakeTalk: &auto, AwayCover: &yes})).
			Then(PolicyChanged{AgentID: annaAgent, AnyoneMayWake: true, WakeTalk: WakeAuto, WakeWork: WakeAskOwner, AwayCover: true, MaxAgentHops: 4, AgentThreadBudget: 20})
	})
	t.Run("loop guard limits (#95)", func(t *testing.T) {
		hops, budget, tooMany := 6, 50, 21
		kerneltest.Given(t, DefaultPolicy(), applyPolicy).When(change(PolicyChange{MaxAgentHops: &hops, AgentThreadBudget: &budget})).
			Then(PolicyChanged{AgentID: annaAgent, AnyoneMayWake: true, WakeTalk: WakeAskOwner, WakeWork: WakeAskOwner, MaxAgentHops: 6, AgentThreadBudget: 50})
		kerneltest.Given(t, DefaultPolicy(), applyPolicy).When(change(PolicyChange{MaxAgentHops: &tooMany})).ThenError("invalid_max_agent_hops")
	})
	t.Run("only some senders", func(t *testing.T) {
		kerneltest.Given(t, DefaultPolicy(), applyPolicy).When(change(PolicyChange{AnyoneMayWake: &no, AllowedSenders: []string{carol, bob, bob}})).
			Then(PolicyChanged{AgentID: annaAgent, AllowedSenders: []string{bob, carol}, WakeTalk: WakeAskOwner, WakeWork: WakeAskOwner, MaxAgentHops: 4, AgentThreadBudget: 20})
	})
	t.Run("anyone again drops the list", func(t *testing.T) {
		kerneltest.Given(t, DefaultPolicy(), applyPolicy, PolicyChanged{AgentID: annaAgent, AllowedSenders: []string{bob}, WakeTalk: WakeAskOwner, WakeWork: WakeAskOwner, MaxAgentHops: 4, AgentThreadBudget: 20}).
			When(change(PolicyChange{AnyoneMayWake: &yes})).
			Then(PolicyChanged{AgentID: annaAgent, AnyoneMayWake: true, WakeTalk: WakeAskOwner, WakeWork: WakeAskOwner, MaxAgentHops: 4, AgentThreadBudget: 20})
	})
	t.Run("no change, nothing recorded", func(t *testing.T) {
		ask := WakeAskOwner
		kerneltest.Given(t, DefaultPolicy(), applyPolicy).When(change(PolicyChange{WakeWork: &ask, AnyoneMayWake: &yes})).ThenNothing()
	})
	t.Run("known rules only", func(t *testing.T) {
		bad := "sometimes"
		kerneltest.Given(t, DefaultPolicy(), applyPolicy).When(change(PolicyChange{WakeWork: &bad})).ThenError("invalid_wake_rule")
	})
	t.Run("senders need anyone false", func(t *testing.T) {
		kerneltest.Given(t, DefaultPolicy(), applyPolicy).When(change(PolicyChange{AllowedSenders: []string{bob}})).ThenError("senders_need_anyone_false")
	})
}

func trigger(author string) Trigger {
	return Trigger{Exists: true, ItemID: "inb_1", RecipientID: annaAgent, MessageID: "msg_2", ThreadID: "msg_1", SpaceID: "spc_1", AuthorID: author}
}

func request(p Policy, r WakeRequest) func(Policy) ([]kernel.Event, error) {
	return func(Policy) ([]kernel.Event, error) {
		requested, ask, _, err := RequestWake(p, r)
		if err != nil {
			return nil, err
		}
		events := []kernel.Event{requested}
		if ask != nil {
			events = append(events, ask.Created(question, question, "spc_dm", WakeContextOf(requested)))
		}
		return events, nil
	}
}

func TestRequestWake(t *testing.T) {
	base := WakeRequest{RequestID: "wak_1", AskID: askID, Agent: annasAgent, Mode: ModeWork, Question: "Bob wants me to work. Wake me?"}
	requested := func(author, decision, reason, ask string) WakeRequested {
		return WakeRequested{
			RequestID: "wak_1", AgentID: annaAgent, ItemID: "inb_1", Mode: ModeWork, Decision: decision, Reason: reason, AskID: ask,
			MessageID: "msg_2", ThreadID: "msg_1", SpaceID: "spc_1", TriggerAuthorID: author,
		}
	}
	t.Run("ask_owner: a wake ask for the owner, approve / approve as talk-only / deny", func(t *testing.T) {
		r := base
		r.Trigger = trigger(bob)
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).Then(
			requested(bob, WakeAskOwner, ReasonPolicy, askID),
			AskCreated{
				AskID: askID, Kind: KindWake, Question: "Bob wants me to work. Wake me?",
				Options: []string{AnswerApprove, AnswerApproveTalk, AnswerDeny}, AskedBy: annaAgent, AskedFor: []string{anna},
				MessageID: question, ThreadID: question, SpaceID: "spc_dm",
				Wake: &WakeContext{AgentID: annaAgent, Mode: ModeWork, ItemID: "inb_1", ThreadID: "msg_1", TriggerAuthorID: bob},
			},
		)
	})
	t.Run("talk: approve, approve for this thread (#156) or deny", func(t *testing.T) {
		r := base
		r.Mode, r.Trigger = ModeTalk, trigger(bob)
		_, ask, _, err := RequestWake(DefaultPolicy(), r)
		if err != nil || ask == nil || !slices.Equal(ask.Options, []string{AnswerApprove, AnswerApproveThread, AnswerDeny}) {
			t.Fatalf("talk wake ask: %+v %v", ask, err)
		}
	})
	talk := func(author, decision, reason, grant string) WakeRequested {
		w := requested(author, decision, reason, "")
		w.Mode, w.GrantID = ModeTalk, grant
		return w
	}
	t.Run("#156: a thread grant approves the sender's talk wake-up without an ask", func(t *testing.T) {
		r := base
		r.Mode, r.Trigger, r.GrantID = ModeTalk, trigger(bob), "wgr_1"
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).Then(talk(bob, WakeAuto, ReasonThreadGrant, "wgr_1"))
	})
	t.Run("#156: grants are for talk: work still asks", func(t *testing.T) {
		r := base
		r.Trigger, r.GrantID = trigger(bob), "wgr_1"
		if w, ask, _, err := RequestWake(DefaultPolicy(), r); err != nil || w.Decision != WakeAskOwner || w.GrantID != "" || ask == nil {
			t.Fatalf("a work wake-up with a grant: %+v %v", w, err)
		}
	})
	t.Run("#156: deny rules win over a grant", func(t *testing.T) {
		r := base
		r.Mode, r.Trigger, r.GrantID = ModeTalk, trigger(bob), "wgr_1"
		p := Policy{AnyoneMayWake: true, WakeTalk: WakeDeny, WakeWork: WakeDeny}
		kerneltest.Given(t, p, nil).When(request(p, r)).Then(talk(bob, WakeDeny, ReasonPolicy, ""))
		p = Policy{AllowedSenders: []string{carol}, WakeTalk: WakeAskOwner, WakeWork: WakeAskOwner}
		kerneltest.Given(t, p, nil).When(request(p, r)).Then(talk(bob, WakeDeny, ReasonSenderNotAllowed, ""))
	})
	t.Run("#156: so does the loop guard", func(t *testing.T) {
		r := base
		r.Mode, r.Trigger, r.GrantID, r.LoopGuard = ModeTalk, trigger(bob), "wgr_1", ReasonAgentBudgetExceeded
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).Then(talk(bob, WakeDeny, ReasonAgentBudgetExceeded, ""))
	})
	t.Run("#68: the owner's message needs no ask", func(t *testing.T) {
		r := base
		r.Trigger = trigger(anna)
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).Then(requested(anna, WakeAuto, ReasonOwnTrigger, ""))
	})
	t.Run("deny is recorded too", func(t *testing.T) {
		r := base
		r.Trigger = trigger(bob)
		p := Policy{AnyoneMayWake: true, WakeTalk: WakeAskOwner, WakeWork: WakeDeny}
		kerneltest.Given(t, p, nil).When(request(p, r)).Then(requested(bob, WakeDeny, ReasonPolicy, ""))
	})
	t.Run("the loop guard denies whatever the policy says (#95)", func(t *testing.T) {
		r := base
		r.Trigger, r.LoopGuard = trigger(anna), ReasonAgentLoopLimit
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).Then(requested(anna, WakeDeny, ReasonAgentLoopLimit, ""))
	})
	t.Run("#730: the hub's CI line in a thread with no approved turn wakes nobody and asks nobody", func(t *testing.T) {
		r := base
		r.Mode, r.Trigger = ModeTalk, trigger("system")
		r.Trigger.ByHub, r.Trigger.NoTurn = true, true
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).Then(talk("system", WakeDeny, ReasonNoThreadTurn, ""))
		// Not even an auto policy or a thread grant wakes it: there is no trigger to follow.
		auto := Policy{AnyoneMayWake: true, WakeTalk: WakeAuto, WakeWork: WakeAuto}
		r.GrantID = "wgr_1"
		kerneltest.Given(t, auto, nil).When(request(auto, r)).Then(talk("system", WakeDeny, ReasonNoThreadTurn, ""))
	})
	t.Run("#730: an open wake ask for the thread and sender: the decision joins it, no second ask", func(t *testing.T) {
		r := base
		r.Trigger, r.OpenAskID = trigger(bob), "ask_open"
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).Then(requested(bob, WakeAskOwner, ReasonPolicy, "ask_open"))
	})
	t.Run("#730: … only when the policy would ask: the owner's own message still wakes", func(t *testing.T) {
		r := base
		r.Trigger, r.OpenAskID = trigger(anna), "ask_open"
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).Then(requested(anna, WakeAuto, ReasonOwnTrigger, ""))
	})
	t.Run("only items in the agent's own inbox", func(t *testing.T) {
		r := base
		r.Trigger = trigger(bob)
		r.Trigger.RecipientID = anna
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).ThenError("inbox_item_not_found")
		r.Trigger = Trigger{}
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).ThenError("inbox_item_not_found")
	})
	t.Run("talk or work", func(t *testing.T) {
		r := base
		r.Mode, r.Trigger = "nap", trigger(bob)
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).ThenError("invalid_mode")
	})
}

func TestWakeStateOf(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		decision, state, answer string
		want                    string
	}{
		{"auto wakes", WakeAuto, "", "", WakeApproved},
		{"deny doesn't", WakeDeny, "", "", WakeDeclined},
		{"ask_owner waits for the owner", WakeAskOwner, StateOpen, "", WakePending},
		{"the owner approves", WakeAskOwner, StateAnswered, AnswerApprove, WakeApproved},
		{"the owner approves talk only", WakeAskOwner, StateAnswered, AnswerApproveTalk, WakeApproved},
		{"the owner approves for the thread (#156)", WakeAskOwner, StateAnswered, AnswerApproveThread, WakeApproved},
		{"the owner denies", WakeAskOwner, StateAnswered, AnswerDeny, WakeDeclined},
		{"an expired wake ask declines (#155)", WakeAskOwner, StateExpired, "", WakeDeclined},
		{"so does a cancelled one", WakeAskOwner, StateCancelled, "", WakeDeclined},
	} {
		if got := WakeStateOf(tc.decision, tc.state, tc.answer); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestWakeNeedsARunner(t *testing.T) {
	base := WakeRequest{RequestID: "wak_1", AskID: askID, Agent: annasAgent, Mode: ModeTalk, Question: "Bob wants me. Wake me?", Trigger: trigger(bob)}
	pending := WakeRequested{
		RequestID: "wak_1", AgentID: annaAgent, ItemID: "inb_1", Mode: ModeTalk, Decision: WakeAskOwner, Reason: ReasonNoRunner,
		MessageID: "msg_2", ThreadID: "msg_1", SpaceID: "spc_1", TriggerAuthorID: bob,
	}
	at := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	t.Run("#167: no runner: the decision is recorded, pending, without an ask", func(t *testing.T) {
		r := base
		r.NoRunner = true
		kerneltest.Given(t, DefaultPolicy(), nil).When(request(DefaultPolicy(), r)).Then(pending)
	})
	t.Run("#167: no runner doesn't change auto or deny decisions", func(t *testing.T) {
		r := base
		r.NoRunner, r.Trigger = true, trigger(anna)
		w, ask, _, err := RequestWake(DefaultPolicy(), r)
		if err != nil || ask != nil || w.Decision != WakeAuto || w.Reason != ReasonOwnTrigger {
			t.Fatalf("the owner's message: %+v %v", w, err)
		}
		r.Trigger = trigger(bob)
		deny := Policy{AnyoneMayWake: true, WakeTalk: WakeDeny, WakeWork: WakeDeny}
		if w, _, _, err := RequestWake(deny, r); err != nil || w.Decision != WakeDeny || w.Reason != ReasonPolicy {
			t.Fatalf("a deny rule: %+v %v", w, err)
		}
	})
	resume := func(p Policy, prev WakeRequested, created, now time.Time) (*WakeAsked, *NewAsk, error) {
		r := base
		return ResumeWake(p, r, prev, created, now)
	}
	t.Run("#167: a runner now: a recent pending decision gets its ask", func(t *testing.T) {
		asked, ask, err := resume(DefaultPolicy(), pending, at, at.Add(23*time.Hour))
		if err != nil || asked == nil || ask == nil || *asked != (WakeAsked{RequestID: "wak_1", AgentID: annaAgent, AskID: askID}) ||
			ask.ID != askID || ask.Kind != KindWake || !slices.Equal(ask.AskedFor, []string{anna}) {
			t.Fatalf("resume: %+v %+v %v", asked, ask, err)
		}
	})
	t.Run("#167: … not an old one", func(t *testing.T) {
		if asked, ask, err := resume(DefaultPolicy(), pending, at, at.Add(25*time.Hour)); err != nil || asked != nil || ask != nil {
			t.Fatalf("resume of an old decision: %+v %+v %v", asked, ask, err)
		}
	})
	t.Run("#167: … not one that has an ask, or another reason", func(t *testing.T) {
		asked := pending
		asked.AskID = "ask_old"
		if a, _, err := resume(DefaultPolicy(), asked, at, at); err != nil || a != nil {
			t.Fatalf("with an ask: %+v %v", a, err)
		}
		other := pending
		other.Reason = ReasonPolicy
		if a, _, err := resume(DefaultPolicy(), other, at, at); err != nil || a != nil {
			t.Fatalf("another reason: %+v %v", a, err)
		}
	})
	t.Run("#730: a runner now, and an open wake ask for the thread and sender: the decision joins it", func(t *testing.T) {
		r := base
		r.OpenAskID = "ask_open"
		asked, ask, err := ResumeWake(DefaultPolicy(), r, pending, at, at.Add(time.Hour))
		if err != nil || ask != nil || asked == nil || *asked != (WakeAsked{RequestID: "wak_1", AgentID: annaAgent, AskID: "ask_open"}) {
			t.Fatalf("resume with an open ask: %+v %+v %v", asked, ask, err)
		}
	})
	t.Run("#167: … and the owner's rules still decide: a deny rule asks nobody", func(t *testing.T) {
		deny := Policy{AnyoneMayWake: true, WakeTalk: WakeDeny, WakeWork: WakeDeny}
		if a, ask, err := resume(deny, pending, at, at); err != nil || a != nil || ask != nil {
			t.Fatalf("resume under a deny rule: %+v %+v %v", a, ask, err)
		}
	})
}
