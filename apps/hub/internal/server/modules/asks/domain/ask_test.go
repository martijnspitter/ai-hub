package domain

import (
	"strings"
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
	askID     = "ask_1"
	question  = "msg_q"
)

var now = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// apply folds ask events into the state decisions see, the way the read model does.
func apply(a Ask, e kernel.Event) Ask {
	switch ev := e.(type) {
	case AskCreated:
		return Ask{
			Exists: true, ID: ev.AskID, Kind: ev.Kind, State: StateOpen, Options: ev.Options, AskedFor: ev.AskedFor,
			MessageID: ev.MessageID, ThreadID: ev.ThreadID, ExpiresAt: ev.ExpiresAt,
		}
	case AskAnswered:
		a.State = StateAnswered
	case AskExpired:
		a.State = StateExpired
	case AskCancelled:
		a.State = StateCancelled
	}
	return a
}

func created(kind string, options []string, expiresAt *time.Time, askedFor ...string) AskCreated {
	return AskCreated{
		AskID: askID, Kind: kind, Question: "Ship it?", Options: options, AskedBy: annaAgent, AskedFor: askedFor,
		MessageID: question, ThreadID: question, SpaceID: "spc_1", ExpiresAt: expiresAt,
	}
}

func answer(by, text string, at time.Time) func(Ask) ([]kernel.Event, error) {
	return func(a Ask) ([]kernel.Event, error) {
		e, err := Answer(a, by, text, "", at)
		if err != nil {
			return nil, err
		}
		return []kernel.Event{e}, nil
	}
}

func TestNewAskValidate(t *testing.T) {
	later := now.Add(time.Hour)
	ok := NewAsk{ID: askID, Kind: KindApprove, Question: "  Merge #12?  ", AskedBy: annaAgent, AskedFor: []string{anna}, ExpiresAt: &later}
	got, err := ok.Validate(now)
	if err != nil || got.Question != "Merge #12?" || len(got.Options) != 2 || got.Options[0] != AnswerApprove || got.Options[1] != AnswerDeny {
		t.Fatalf("approve ask: %+v %v", got, err)
	}
	withConsequence := NewAsk{ID: askID, Kind: KindApprove, Question: "q", AskedBy: bob, AskedFor: []string{anna}, Consequence: "  Deploys it. ", Irreversible: true}
	if got, err := withConsequence.Validate(now); err != nil || got.Consequence != "Deploys it." || !got.Irreversible {
		t.Fatalf("consequence: %+v %v", got, err)
	}
	choice := NewAsk{ID: askID, Kind: KindChoice, Question: "Which?", Options: []string{" a ", "b"}, AskedBy: bob, AskedFor: []string{anna, carol}}
	if got, err := choice.Validate(now); err != nil || got.Options[0] != "a" {
		t.Fatalf("choice ask: %+v %v", got, err)
	}

	earlier := now.Add(-time.Minute)
	for _, tc := range []struct {
		name string
		ask  NewAsk
		code string
	}{
		{"empty question", NewAsk{Kind: KindText, Question: " ", AskedBy: bob, AskedFor: []string{anna}}, "empty_question"},
		{"wake asks are the hub's", NewAsk{Kind: KindWake, Question: "q", AskedBy: annaAgent, AskedFor: []string{anna}}, "invalid_ask_kind"},
		{"choice needs two options", NewAsk{Kind: KindChoice, Question: "q", Options: []string{"a"}, AskedBy: bob, AskedFor: []string{anna}}, "invalid_options"},
		{"choice options differ", NewAsk{Kind: KindChoice, Question: "q", Options: []string{"a", "A"}, AskedBy: bob, AskedFor: []string{anna}}, "duplicate_option"},
		{"text has no options", NewAsk{Kind: KindText, Question: "q", Options: []string{"a", "b"}, AskedBy: bob, AskedFor: []string{anna}}, "options_not_allowed"},
		{"somebody is asked", NewAsk{Kind: KindText, Question: "q", AskedBy: bob}, "nobody_asked"},
		{"only people are asked", NewAsk{Kind: KindText, Question: "q", AskedBy: bob, AskedFor: []string{annaAgent}}, "ask_people_only"},
		{"not yourself", NewAsk{Kind: KindText, Question: "q", AskedBy: bob, AskedFor: []string{bob}}, "cannot_ask_yourself"},
		{"deadline in the future", NewAsk{Kind: KindText, Question: "q", AskedBy: bob, AskedFor: []string{anna}, ExpiresAt: &earlier}, "invalid_expiry"},
		{"text asks have no consequence", NewAsk{Kind: KindText, Question: "q", AskedBy: bob, AskedFor: []string{anna}, Consequence: "x"}, "consequence_not_allowed"},
		{"nor are irreversible", NewAsk{Kind: KindText, Question: "q", AskedBy: bob, AskedFor: []string{anna}, Irreversible: true}, "consequence_not_allowed"},
		{"consequence is one line", NewAsk{Kind: KindApprove, Question: "q", AskedBy: bob, AskedFor: []string{anna}, Consequence: "a\nb"}, "invalid_consequence"},
		{"consequence without bidi controls", NewAsk{Kind: KindApprove, Question: "q", AskedBy: bob, AskedFor: []string{anna}, Consequence: "a\u202eb"}, "invalid_consequence"},
		{"consequence is short", NewAsk{Kind: KindApprove, Question: "q", AskedBy: bob, AskedFor: []string{anna}, Consequence: strings.Repeat("x", 301)}, "consequence_too_long"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kerneltest.Given(t, tc.ask, nil).When(func(n NewAsk) ([]kernel.Event, error) {
				_, err := n.Validate(now)
				return nil, err
			}).ThenError(tc.code)
		})
	}
}

func TestAnswer(t *testing.T) {
	approve := created(KindApprove, []string{AnswerApprove, AnswerDeny}, nil, anna, carol)
	t.Run("one of the people asked answers", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, approve).When(answer(carol, "Approve", now)).
			Then(AskAnswered{AskID: askID, MessageID: question, Answer: AnswerApprove, AnsweredBy: carol})
	})
	t.Run("nobody else, not the asker", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, approve).When(answer(annaAgent, "approve", now)).ThenError("not_asked")
	})
	t.Run("not the asked person's agent", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindApprove, []string{AnswerApprove, AnswerDeny}, nil, bob)).
			When(answer(bobAgent, "approve", now)).ThenError("not_asked")
	})
	t.Run("an answer is final", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, approve, AskAnswered{AskID: askID, Answer: AnswerDeny, AnsweredBy: anna}).
			When(answer(carol, "approve", now)).ThenError("ask_closed")
	})
	t.Run("not once its question was deleted", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, approve, AskCancelled{AskID: askID, MessageID: question}).
			When(answer(anna, "approve", now)).ThenError("ask_closed")
	})
	t.Run("one of the options", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, approve).When(answer(anna, "maybe", now)).ThenError("invalid_answer")
	})
	t.Run("choices keep their spelling", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindChoice, []string{"Postgres", "SQLite"}, nil, anna)).
			When(answer(anna, "sqlite", now)).Then(AskAnswered{AskID: askID, MessageID: question, Answer: "SQLite", AnsweredBy: anna})
	})
	t.Run("text is free, but not empty", func(t *testing.T) {
		text := created(KindText, nil, nil, anna)
		kerneltest.Given(t, Ask{}, apply, text).When(answer(anna, "  after lunch ", now)).
			Then(AskAnswered{AskID: askID, MessageID: question, Answer: "after lunch", AnsweredBy: anna})
		kerneltest.Given(t, Ask{}, apply, text).When(answer(anna, " ", now)).ThenError("empty_answer")
	})
	t.Run("wake asks: approve as talk-only", func(t *testing.T) {
		wake := created(KindWake, []string{AnswerApprove, AnswerApproveTalk, AnswerDeny}, nil, anna)
		kerneltest.Given(t, Ask{}, apply, wake).When(answer(anna, "approve-talk", now)).
			Then(AskAnswered{AskID: askID, MessageID: question, Answer: AnswerApproveTalk, AnsweredBy: anna})
	})
	t.Run("not after its deadline", func(t *testing.T) {
		deadline := now.Add(time.Hour)
		kerneltest.Given(t, Ask{}, apply, created(KindApprove, []string{AnswerApprove, AnswerDeny}, &deadline, anna)).
			When(answer(anna, "approve", deadline)).ThenError("ask_closed")
	})
	t.Run("unknown asks", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply).When(answer(anna, "approve", now)).ThenError("ask_not_found")
	})
}

func TestAnswerByReply(t *testing.T) {
	reply := func(by, thread, text string) func(Ask) ([]kernel.Event, error) {
		return func(a Ask) ([]kernel.Event, error) {
			e, err := AnswerByReply(a, by, thread, text, now)
			if err != nil {
				return nil, err
			}
			return []kernel.Event{e}, nil
		}
	}
	text := created(KindText, nil, nil, anna)
	t.Run("the reply of the person asked, in the ask's thread, is the answer", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, text).When(reply(anna, question, " after lunch ")).
			Then(AskAnswered{AskID: askID, MessageID: question, Answer: "after lunch", AnsweredBy: anna})
	})
	t.Run("not their agent, nor anyone else", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, text).When(reply(annaAgent, question, "x")).ThenError("not_asked")
		kerneltest.Given(t, Ask{}, apply, text).When(reply(bob, question, "x")).ThenError("not_asked")
	})
	t.Run("not a reply in another thread", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, text).When(reply(anna, "msg_other", "x")).ThenError("ask_not_in_thread")
	})
	t.Run("choice, approve and wake asks are never answered by a reply", func(t *testing.T) {
		for _, c := range []AskCreated{
			created(KindChoice, []string{"a", "b"}, nil, anna),
			created(KindApprove, []string{AnswerApprove, AnswerDeny}, nil, anna),
			created(KindWake, []string{AnswerApprove, AnswerDeny}, nil, anna),
		} {
			kerneltest.Given(t, Ask{}, apply, c).When(reply(anna, question, "approve")).ThenError("reply_cannot_answer")
		}
	})
	t.Run("not a closed ask, not an empty reply", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, text, AskAnswered{AskID: askID, Answer: "x", AnsweredBy: anna}).
			When(reply(anna, question, "again")).ThenError("ask_closed")
		kerneltest.Given(t, Ask{}, apply, text).When(reply(anna, question, " ")).ThenError("empty_answer")
	})
	t.Run("unknown asks", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply).When(reply(anna, question, "x")).ThenError("ask_not_found")
	})
}

func TestExpire(t *testing.T) {
	deadline := now.Add(time.Hour)
	open := created(KindText, nil, &deadline, anna)
	expire := func(at time.Time) func(Ask) ([]kernel.Event, error) {
		return func(a Ask) ([]kernel.Event, error) { return Expire(a, at), nil }
	}
	t.Run("at its deadline", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, open).When(expire(deadline)).Then(AskExpired{AskID: askID, MessageID: question})
	})
	t.Run("not before", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, open).When(expire(deadline.Add(-time.Second))).ThenNothing()
	})
	t.Run("not once answered", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, open, AskAnswered{AskID: askID, Answer: "yes", AnsweredBy: anna}).
			When(expire(deadline)).ThenNothing()
	})
	t.Run("not twice", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, open, AskExpired{AskID: askID}).When(expire(deadline)).ThenNothing()
	})
	t.Run("never without a deadline", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindText, nil, nil, anna)).When(expire(deadline.Add(1000 * time.Hour))).ThenNothing()
	})
}

// Deleting an ask's question cancels it while it is open (#117).
func TestCancel(t *testing.T) {
	cancel := func(a Ask) ([]kernel.Event, error) { return Cancel(a), nil }
	t.Run("an open ask", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindApprove, []string{AnswerApprove, AnswerDeny}, nil, anna)).
			When(cancel).Then(AskCancelled{AskID: askID, MessageID: question})
	})
	t.Run("a wake ask: the agent stays asleep", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindWake, []string{AnswerApprove, AnswerDeny}, nil, anna)).
			When(cancel).Then(AskCancelled{AskID: askID, MessageID: question})
	})
	t.Run("an open ask past its deadline", func(t *testing.T) {
		deadline := now.Add(-time.Hour)
		kerneltest.Given(t, Ask{}, apply, created(KindText, nil, &deadline, anna)).
			When(cancel).Then(AskCancelled{AskID: askID, MessageID: question})
	})
	t.Run("not once answered", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindText, nil, nil, anna), AskAnswered{AskID: askID, Answer: "yes", AnsweredBy: anna}).
			When(cancel).ThenNothing()
	})
	t.Run("not once expired", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindText, nil, nil, anna), AskExpired{AskID: askID}).When(cancel).ThenNothing()
	})
	t.Run("not twice", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindText, nil, nil, anna), AskCancelled{AskID: askID}).When(cancel).ThenNothing()
	})
	t.Run("unknown asks", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply).When(cancel).ThenNothing()
	})
}

// An open ask's question can't be edited (#128); once the ask is closed, or for a message that asks nothing, it can.
func TestCheckQuestionEdit(t *testing.T) {
	approve := created(KindApprove, []string{AnswerApprove, AnswerDeny}, nil, anna)
	edit := func(a Ask) ([]kernel.Event, error) { return nil, CheckQuestionEdit(a) }
	kerneltest.Given(t, Ask{}, apply, approve).When(edit).ThenError("ask_question_locked")
	kerneltest.Given(t, Ask{}, apply, approve, AskAnswered{AskID: askID, MessageID: question, Answer: AnswerApprove, AnsweredBy: anna}).
		When(edit).ThenNothing()
	kerneltest.Given(t, Ask{}, apply, approve, AskExpired{AskID: askID, MessageID: question}).When(edit).ThenNothing()
	kerneltest.Given(t, Ask{}, apply).When(edit).ThenNothing()
}

// A choice or approve answer carries a note (#406); a text or wake ask refuses one.
func TestAnswerWithNote(t *testing.T) {
	withNote := func(by, text, note string) func(Ask) ([]kernel.Event, error) {
		return func(a Ask) ([]kernel.Event, error) {
			e, err := Answer(a, by, text, note, now)
			if err != nil {
				return nil, err
			}
			return []kernel.Event{e}, nil
		}
	}
	approve := created(KindApprove, []string{AnswerApprove, AnswerDeny}, nil, anna)
	choice := created(KindChoice, []string{"Redis", "Postgres"}, nil, anna)
	t.Run("a choice carries a trimmed note", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, choice).When(withNote(anna, "postgres", "  Rename the flag.\n")).
			Then(AskAnswered{AskID: askID, MessageID: question, Answer: "Postgres", AnsweredBy: anna, Note: "Rename the flag."})
	})
	t.Run("an approval carries a note", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, approve).When(withNote(anna, "approve", "but keep the old endpoint for a week")).
			Then(AskAnswered{AskID: askID, MessageID: question, Answer: AnswerApprove, AnsweredBy: anna, Note: "but keep the old endpoint for a week"})
	})
	t.Run("a blank note is none", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, approve).When(withNote(anna, "deny", "  \n")).
			Then(AskAnswered{AskID: askID, MessageID: question, Answer: AnswerDeny, AnsweredBy: anna})
	})
	t.Run("a text ask refuses a note", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindText, nil, nil, anna)).When(withNote(anna, "Thursday", "more")).ThenError("note_not_allowed")
	})
	t.Run("a wake ask refuses a note", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, created(KindWake, []string{AnswerApprove, AnswerDeny}, nil, anna)).
			When(withNote(anna, "approve", "more")).ThenError("note_not_allowed")
	})
	t.Run("a note has a limit", func(t *testing.T) {
		kerneltest.Given(t, Ask{}, apply, approve).When(withNote(anna, "approve", strings.Repeat("x", MaxNote+1))).ThenError("note_too_long")
		kerneltest.Given(t, Ask{}, apply, approve).When(withNote(anna, "approve", strings.Repeat("x", MaxNote))).
			Then(AskAnswered{AskID: askID, MessageID: question, Answer: AnswerApprove, AnsweredBy: anna, Note: strings.Repeat("x", MaxNote)})
	})
	t.Run("the note is under the answer in its message", func(t *testing.T) {
		want := "**Postgres** (answer to ask_1)\n\nRename the flag to `cache_backend`."
		if got := AnswerBody("ask_1", KindChoice, "Postgres", "Rename the flag to `cache_backend`."); got != want {
			t.Fatalf("body %q, want %q", got, want)
		}
	})
}

func TestAnswerLabelAndBody(t *testing.T) {
	for _, tc := range []struct{ name, kind, answer, label, body string }{
		{"text", KindText, "Thursday.", "Thursday.", "**Thursday.** (answer to ask_1)"},
		{"choice", KindChoice, "B · Postgres", "B · Postgres", "**B · Postgres** (answer to ask_1)"},
		{"approve", KindApprove, AnswerApprove, "Approved", "**Approved** (answer to ask_1)"},
		{"deny", KindApprove, AnswerDeny, "Denied", "**Denied** (answer to ask_1)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := AnswerLabel(tc.kind, tc.answer); got != tc.label {
				t.Fatalf("label %q, want %q", got, tc.label)
			}
			if got := AnswerBody("ask_1", tc.kind, tc.answer, ""); got != tc.body {
				t.Fatalf("body %q, want %q", got, tc.body)
			}
		})
	}
}

// Closing the thread anyway cancels the open ask that is for the closer alone, with the reason the asker sees (#545).
// An ask that is also for someone else stays open: one person can't withdraw a question meant for another.
func TestCancelForClosedThread(t *testing.T) {
	annaUnit := []string{anna, annaAgent}
	cancel := func(a Ask) ([]kernel.Event, error) { return CancelForClosedThread(a, annaUnit), nil }
	open := created(KindApprove, []string{AnswerApprove, AnswerDeny}, nil, anna)
	kerneltest.Given(t, Ask{}, apply, open).When(cancel).Then(AskCancelled{AskID: askID, MessageID: question, Reason: CancelThreadClosed})
	kerneltest.Given(t, Ask{}, apply, created(KindApprove, []string{AnswerApprove, AnswerDeny}, nil, anna, annaAgent)).When(cancel).
		Then(AskCancelled{AskID: askID, MessageID: question, Reason: CancelThreadClosed})
	kerneltest.Given(t, Ask{}, apply, created(KindApprove, []string{AnswerApprove, AnswerDeny}, nil, anna, bob)).When(cancel).ThenNothing()
	kerneltest.Given(t, Ask{}, apply, open, AskCancelled{AskID: askID, MessageID: question, Reason: CancelThreadClosed}).When(cancel).ThenNothing()
	kerneltest.Given(t, Ask{}, apply, open, AskAnswered{AskID: askID, MessageID: question, Answer: AnswerApprove, AnsweredBy: anna}).When(cancel).ThenNothing()
}

func TestForOthersToo(t *testing.T) {
	if !ForOthersToo(Ask{AskedFor: []string{anna, bob}}, []string{anna, annaAgent}) {
		t.Fatal("an ask for Anna and Bob is for someone else too")
	}
	if ForOthersToo(Ask{AskedFor: []string{anna, annaAgent}}, []string{anna, annaAgent}) {
		t.Fatal("an ask for Anna's unit alone is not")
	}
}
