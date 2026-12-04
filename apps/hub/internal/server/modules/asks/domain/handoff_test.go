package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

func handoffCode(err error) string {
	var ke *kernel.Error
	if errors.As(err, &ke) {
		return ke.Code
	}
	return ""
}

func newHandoff() NewHandoff {
	return NewHandoff{
		HandoffID: "hnd_1", AskID: "ask_1", RequesterID: "agt_anna", AgentID: "agt_bob", OwnerID: "usr_bob",
		ThreadID: "msg_1", SpaceID: "spc_1", What: "  Add the retry column.  ", Repo: "github.com/acme/api",
	}
}

func TestRequestingAHandoffChecksWhoAsksWhomAndWhat(t *testing.T) {
	ev, err := RequestHandoff(newHandoff())
	if err != nil || ev.What != "Add the retry column." || ev.OwnerID != "usr_bob" || ev.AskID != "ask_1" {
		t.Fatalf("a valid request: %+v %v", ev, err)
	}
	for name, tc := range map[string]struct {
		change func(*NewHandoff)
		code   string
	}{
		"a person is not an agent": {func(n *NewHandoff) { n.AgentID = "usr_bob" }, "handoff_agents_only"},
		"an agent without owner":   {func(n *NewHandoff) { n.OwnerID = "" }, "handoff_no_owner"},
		"your own agent":           {func(n *NewHandoff) { n.RequesterOwns = true }, "handoff_own_agent"},
		"yourself":                 {func(n *NewHandoff) { n.RequesterID = n.AgentID }, "handoff_own_agent"},
		"nothing to do":            {func(n *NewHandoff) { n.What = "  " }, "invalid_handoff_what"},
		"too much to do":           {func(n *NewHandoff) { n.What = strings.Repeat("a", MaxHandoffWhat+1) }, "invalid_handoff_what"},
		"a repo with spaces":       {func(n *NewHandoff) { n.Repo = "acme web" }, "invalid_handoff_repo"},
	} {
		n := newHandoff()
		tc.change(&n)
		if _, err := RequestHandoff(n); handoffCode(err) != tc.code {
			t.Errorf("%s: want %s, got %v", name, tc.code, err)
		}
	}
}

func TestTheOwnersAnswerDecidesARequestedHandoff(t *testing.T) {
	requested := Handoff{Exists: true, ID: "hnd_1", AgentID: "agt_bob", OwnerID: "usr_bob", State: HandoffRequested}
	for answer, want := range map[string]string{
		"work":    TypeHandoffAccepted,
		"talk":    TypeHandoffAccepted,
		"decline": TypeHandoffDeclined,
	} {
		ev, err := AnswerHandoff(requested, "usr_bob", answer, "msg_brief")
		if err != nil || ev.EventType() != want {
			t.Fatalf("%s: %v %v", answer, ev, err)
		}
	}
	work, _ := AnswerHandoff(requested, "usr_bob", "work", "msg_brief")
	if a := work.(HandoffAcceptedEvent); a.Mode != ModeWork || a.BriefMessageID != "msg_brief" {
		t.Fatalf("accepted as work: %+v", a)
	}
	talk, _ := AnswerHandoff(requested, "usr_bob", "talk", "msg_brief")
	if talk.(HandoffAcceptedEvent).Mode != ModeTalk {
		t.Fatalf("accepted for talk: %+v", talk)
	}
	if _, err := AnswerHandoff(requested, "usr_bob", "later", "m"); handoffCode(err) != "invalid_answer" {
		t.Fatalf("an unknown answer: %v", err)
	}
	decided := requested
	decided.State = HandoffAccepted
	if _, err := AnswerHandoff(decided, "usr_bob", "work", "m"); handoffCode(err) != "handoff_closed" {
		t.Fatalf("deciding twice: %v", err)
	}
}

func TestOnlyTheOwnerGivesTheGoAheadForATalkOnlyHandoff(t *testing.T) {
	talk := Handoff{Exists: true, ID: "hnd_1", AgentID: "agt_bob", OwnerID: "usr_bob", State: HandoffAccepted, Mode: ModeTalk}
	ev, err := GoAhead(talk, "usr_bob", "msg_2")
	if a, ok := ev.(HandoffAcceptedEvent); err != nil || !ok || a.Mode != ModeWork {
		t.Fatalf("the go-ahead: %v %v", ev, err)
	}
	if _, err := GoAhead(talk, "usr_anna", "m"); handoffCode(err) != "handoff_owner_only" {
		t.Fatalf("someone else: %v", err)
	}
	work := talk
	work.Mode = ModeWork
	if _, err := GoAhead(work, "usr_bob", "m"); handoffCode(err) != "handoff_not_talk_only" {
		t.Fatalf("a handoff accepted as work: %v", err)
	}
}

func TestAHandoffBecomesWorkingOnceWhenWorkIsWoken(t *testing.T) {
	h := Handoff{Exists: true, ID: "hnd_1", State: HandoffAccepted, Mode: ModeWork}
	if evs := StartWork(h); len(evs) != 1 || evs[0].EventType() != TypeHandoffWorking {
		t.Fatalf("accepted as work: %v", evs)
	}
	h.State = HandoffWorking
	if evs := StartWork(h); len(evs) != 0 {
		t.Fatalf("already working: %v", evs)
	}
	h.State, h.Mode = HandoffAccepted, ModeTalk
	if evs := StartWork(h); len(evs) != 0 {
		t.Fatalf("talk only never works: %v", evs)
	}
}

func TestOnlyTheAgentAskedReportsTheOutcomeOfAnAcceptedHandoff(t *testing.T) {
	h := Handoff{Exists: true, ID: "hnd_1", AgentID: "agt_bob", State: HandoffWorking, Mode: ModeWork}
	ev, err := FinishHandoff(h, "agt_bob", HandoffDone, " https://github.com/acme/api/pull/1 ", "Done.")
	if f, ok := ev.(HandoffFinishedEvent); err != nil || !ok || f.PRURL != "https://github.com/acme/api/pull/1" {
		t.Fatalf("finish: %v %v", ev, err)
	}
	for name, tc := range map[string]struct {
		agent, outcome, pr string
		state              string
		code               string
	}{
		"another agent":          {"agt_anna", "done", "", HandoffWorking, "handoff_agent_only"},
		"not accepted yet":       {"agt_bob", "done", "", HandoffRequested, "handoff_not_accepted"},
		"already done":           {"agt_bob", "done", "", HandoffDone, "handoff_not_accepted"},
		"an unknown outcome":     {"agt_bob", "maybe", "", HandoffWorking, "invalid_handoff_outcome"},
		"a pull request on fail": {"agt_bob", "failed", "https://x.test/1", HandoffWorking, "invalid_handoff_outcome"},
	} {
		c := h
		c.State = tc.state
		if _, err := FinishHandoff(c, tc.agent, tc.outcome, tc.pr, ""); handoffCode(err) != tc.code {
			t.Errorf("%s: want %s, got %v", name, tc.code, err)
		}
	}
}

func TestAnExpiredApprovalCardCountsAsDeclined(t *testing.T) {
	if got := HandoffStateNow(HandoffRequested, StateExpired); got != HandoffDeclined {
		t.Fatalf("expired: %s", got)
	}
	if got := HandoffStateNow(HandoffRequested, StateOpen); got != HandoffRequested {
		t.Fatalf("open: %s", got)
	}
	if got := HandoffStateNow(HandoffDone, StateExpired); got != HandoffDone {
		t.Fatalf("done: %s", got)
	}
}

// An accepted handoff's brief wakes the agent without a policy ask; work only when accepted as work; the owner's
// deny rule and the loop guard still win; a closed handoff's brief is nobody's work.
func TestTheBriefOfAnAcceptedHandoffDecidesTheWakeUp(t *testing.T) {
	policy := DefaultPolicy() // ask_owner for both modes
	agent := Wakee{AgentID: "agt_bob", OwnerID: "usr_bob"}
	trigger := Trigger{Exists: true, ItemID: "itm_1", RecipientID: "agt_bob", MessageID: "msg_b", ThreadID: "msg_1", SpaceID: "spc_1", AuthorID: "system"}
	wake := func(p Policy, b *HandoffBrief, mode, guard string) Outcome {
		_, _, out, err := RequestWake(p, WakeRequest{
			RequestID: "wak_1", AskID: "ask_1", Agent: agent, Trigger: trigger, Mode: mode, Question: "May I?", Handoff: b, LoopGuard: guard,
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	asWork := &HandoffBrief{ID: "hnd_1", State: HandoffAccepted, Mode: ModeWork}
	talkOnly := &HandoffBrief{ID: "hnd_1", State: HandoffAccepted, Mode: ModeTalk}
	closed := &HandoffBrief{ID: "hnd_1", State: HandoffDone, Mode: ModeWork}
	auto := Outcome{Decision: WakeAuto, Reason: ReasonHandoff}

	if got := wake(policy, nil, ModeTalk, ""); got.Decision != WakeAskOwner {
		t.Fatalf("without a handoff the policy asks: %+v", got)
	}
	if got := wake(policy, asWork, ModeTalk, ""); got != auto {
		t.Fatalf("talk for a handoff accepted as work: %+v", got)
	}
	if got := wake(policy, asWork, ModeWork, ""); got != auto {
		t.Fatalf("work for a handoff accepted as work: %+v", got)
	}
	if got := wake(policy, talkOnly, ModeTalk, ""); got != auto {
		t.Fatalf("talk for a talk-only handoff: %+v", got)
	}
	if got := wake(policy, talkOnly, ModeWork, ""); got.Decision != WakeDeny || got.Reason != ReasonHandoff {
		t.Fatalf("work for a talk-only handoff: %+v", got)
	}
	if got := wake(policy, closed, ModeWork, ""); got.Decision != WakeAskOwner {
		t.Fatalf("a closed handoff's brief falls back to the policy: %+v", got)
	}
	deny := policy
	deny.WakeWork = WakeDeny
	if got := wake(deny, asWork, ModeWork, ""); got.Decision != WakeDeny || got.Reason != ReasonPolicy {
		t.Fatalf("the owner's deny rule wins: %+v", got)
	}
	if got := wake(policy, asWork, ModeWork, ReasonAgentLoopLimit); got.Decision != WakeDeny || got.Reason != ReasonAgentLoopLimit {
		t.Fatalf("the loop guard wins: %+v", got)
	}
}
