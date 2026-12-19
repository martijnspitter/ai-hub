package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/diffanchor"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

func TestWithAnchorPutsTheAnchorAndTheQuoteOnlyOnTheMessageItNames(t *testing.T) {
	t.Parallel()
	a := diffanchor.Anchor{Kind: "diff", DiffID: "art_01m9a2k7ve6ptx6tse9xpqbz3x", Path: "a.go", Side: "new", Line: 9, EndLine: 9}
	q := diffanchor.Quote{Path: "a.go", Lines: []diffanchor.QuoteLine{{T: "+", N: 9, S: "x := 1"}}}
	events := []kernel.Event{MessagePosted{MessageID: "msg_a", ThreadID: "msg_t"}, MessagePosted{MessageID: "msg_b", ThreadID: "msg_t"}}
	out, err := WithAnchor(events, "msg_b", a, q)
	if err != nil {
		t.Fatal(err)
	}
	if first := out[0].(MessagePosted); first.Anchor != nil || first.Quote != nil {
		t.Fatalf("another message got the anchor: %+v", first)
	}
	if second := out[1].(MessagePosted); !reflect.DeepEqual(second.Anchor, &a) || !reflect.DeepEqual(second.Quote, &q) {
		t.Fatalf("the anchored message: %+v", second)
	}
	if events[1].(MessagePosted).Anchor != nil {
		t.Fatal("the events it was given are changed")
	}
	if _, err := WithAnchor(events, "msg_none", a, q); err == nil {
		t.Fatal("an anchor for a message the events don't post is refused")
	}
}

func asked(t *testing.T, in Asked) string {
	t.Helper()
	body, err := AskBody(in)
	if err != nil {
		t.Fatalf("AskBody(%+v): %v", in, err)
	}
	return body
}

func TestAskBodyMentionsWhoIsAskedAndFallsBackToTheDefaultPrompt(t *testing.T) {
	t.Parallel()
	if got := asked(t, Asked{Handle: "bob/agent", Question: "  Why no delay?  "}); got != "@bob/agent Why no delay?" {
		t.Fatalf("the question: %q", got)
	}
	if got := asked(t, Asked{Handle: "@bob/agent"}); got != "@bob/agent "+DefaultPrompt {
		t.Fatalf("the default prompt: %q", got)
	}
}

func TestAPlainCommentMentionsNobodyAndNeedsText(t *testing.T) {
	t.Parallel()
	body := asked(t, Asked{Question: "Needs a test."})
	if body != "Needs a test." || len(MentionedHandles(body)) != 0 {
		t.Fatalf("the comment: %q", body)
	}
	_, err := AskBody(Asked{Question: " \n"})
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "comment_empty" || ke.Hint == "" {
		t.Fatalf("an empty comment: %v", err)
	}
}

func TestAskBodyQuotesAMessageItIsAbout(t *testing.T) {
	t.Parallel()
	body := asked(t, Asked{Handle: "anna/agent", About: &Quoted{Author: "Bob", ID: "msg_01", Text: "first line\nsecond line\n"}})
	if want := "@anna/agent " + DefaultPrompt + "\n\n> **Bob** · msg_01\n> first line\n> second line"; body != want {
		t.Fatalf("the quote:\n%q\nwant\n%q", body, want)
	}
}

func TestAskBodyCutsALongQuoteAndTheQuotedMentionsWakeNobody(t *testing.T) {
	t.Parallel()
	body := asked(t, Asked{Handle: "anna/agent", Question: "?", About: &Quoted{Author: "Bob", ID: "msg_01", Text: "@carol " + strings.Repeat("x", 400)}})
	if !strings.Contains(body, "…") || len(body) > 500 {
		t.Fatalf("a long quote is cut: %d characters", len(body))
	}
	if got := MentionedHandles(body); !reflect.DeepEqual(got, []string{"anna/agent"}) {
		t.Fatalf("only who is asked is mentioned: %v", got)
	}
}
