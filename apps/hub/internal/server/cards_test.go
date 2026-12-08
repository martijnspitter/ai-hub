package server_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// cardInput is a card to post with raw JSON data, so tests can send data the schema doesn't allow.
func cardInput(t *testing.T, typ string, version int, data string) client.CardInput {
	t.Helper()
	c := client.CardInput{Type: typ, Version: version}
	if err := c.Data.UnmarshalJSON([]byte(data)); err != nil {
		t.Fatal(err)
	}
	return c
}

const prFacts = `{"title":"Pull request","rows":[{"label":"PR","value":"#42 agent CLI","link":"https://github.com/acme/web-app/pull/42"},{"label":"Checks","value":"all green"}]}`

const prFactsText = "Pull request\n" +
	"  PR      #42 agent CLI (https://github.com/acme/web-app/pull/42)\n" +
	"  Checks  all green"

// Cards (#86, ADR-0026): posted with a message, read back with their text version through threads, the inbox and
// the event stream; invalid, unknown and secret-bearing cards are refused.
func TestMessagesCarryCards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")
	root := post(t, anna, "dev", "@anna/agent what's the state of #13?")
	events := follow(t, anna, bootstrapSeq(t, anna))

	cards := []client.CardInput{cardInput(t, "facts", 1, prFacts)}
	reply, err := annasAgent.ReplyToThreadWithResponse(ctx, root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "PR is up for #13: green, ready for review.", Cards: &cards})
	if err != nil || reply.JSON201 == nil {
		t.Fatalf("reply with a card: %v %s", err, reply.Body)
	}
	assertFacts := func(where string, m client.Message) {
		t.Helper()
		if m.Cards == nil || len(*m.Cards) != 1 {
			t.Fatalf("%s: want one card: %+v", where, m.Cards)
		}
		c := (*m.Cards)[0]
		data, _ := c.Data.MarshalJSON()
		var got, want any
		_ = json.Unmarshal(data, &got)
		_ = json.Unmarshal([]byte(prFacts), &want)
		if c.Type != "facts" || c.Version != 1 || !reflect.DeepEqual(got, want) || c.Text != prFactsText {
			t.Fatalf("%s: %s@%d %s\n%s", where, c.Type, c.Version, data, c.Text)
		}
	}
	assertFacts("reply_to_thread", *reply.JSON201)

	thread, _ := anna.GetThreadWithResponse(ctx, root.Id, &client.GetThreadParams{})
	if thread.JSON200 == nil || len(thread.JSON200.Messages) != 2 {
		t.Fatalf("get_thread: %s", thread.Body)
	}
	assertFacts("get_thread", thread.JSON200.Messages[1])
	if thread.JSON200.Messages[0].Cards != nil {
		t.Fatalf("a message without cards has none: %+v", thread.JSON200.Messages[0].Cards)
	}

	item, _ := anna.ListInboxWithResponse(ctx, &client.ListInboxParams{})
	if item.JSON200 == nil || len(item.JSON200.Data) != 1 {
		t.Fatalf("anna's inbox: %s", item.Body)
	}
	assertFacts("list_inbox", item.JSON200.Data[0].Message)

	for {
		e := next(t, events)
		if e.Type != "message.posted" {
			continue
		}
		var want any
		_ = json.Unmarshal([]byte(`[{"type":"facts","version":1,"data":`+prFacts+`}]`), &want)
		if !reflect.DeepEqual(e.Payload["cards"], want) {
			t.Fatalf("the event carries the cards as stored: %v", e.Payload["cards"])
		}
		break
	}

	// A direct message carries cards too.
	dm, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"anna/agent"}})
	if dm.JSON201 == nil {
		t.Fatalf("create_direct_conversation: %s", dm.Body)
	}
	direct, _ := anna.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "Here is where we are.", Cards: &cards})
	if direct.JSON201 == nil {
		t.Fatalf("post_direct_message with a card: %s", direct.Body)
	}
	assertFacts("post_direct_message", *direct.JSON201)

	secret := strings.Join([]string{"gh", "p_", strings.Repeat("Zq8Xv2Lm9T", 4)[:36]}, "")
	for _, tc := range []struct {
		name, code, field string
		cards             []client.CardInput
	}{
		{
			"invalid field", "invalid_card", "/cards/0/data/rows/1/value",
			[]client.CardInput{cardInput(t, "facts", 1, `{"rows":[{"label":"a","value":"b"},{"label":"c"}]}`)},
		},
		{
			"escape sequence", "invalid_card", "/cards/0/data/rows/0/label",
			[]client.CardInput{cardInput(t, "facts", 1, `{"rows":[{"label":"\u001b[2Jcleared","value":"b"}]}`)},
		},
		{"unknown type", "unknown_card_type", "", []client.CardInput{cardInput(t, "progress", 1, `{}`)}},
		{
			"secret in card data", "secret_detected", "/cards/0/data/rows/0/value",
			[]client.CardInput{cardInput(t, "facts", 1, `{"rows":[{"label":"token","value":"`+secret+`"}]}`)},
		},
	} {
		r, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
			client.PostMessageRequest{Body: "Status", Cards: &tc.cards})
		p := r.ApplicationproblemJSONDefault
		if r.StatusCode() != 422 || p == nil || p.Code != tc.code || p.Hint == nil {
			t.Errorf("%s: %d %s", tc.name, r.StatusCode(), r.Body)
			continue
		}
		if tc.field != "" && (p.Errors == nil || len(*p.Errors) == 0 || (*p.Errors)[0].Field != tc.field) {
			t.Errorf("%s: want the error at %s: %s", tc.name, tc.field, r.Body)
		}
		if strings.Contains(string(r.Body), secret) {
			t.Errorf("%s: the problem echoes the secret", tc.name)
		}
	}
}

// link@1, table@1 and chart@1 (#89): an agent reports a PR, test timings and a trend; each comes back with its data
// and text version, and a chart that loads remote data is refused.
func TestLinkTableAndChartCards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")

	cards := []client.CardInput{
		cardInput(t, "link", 1, `{"kind":"pull_request","title":"agent CLI","url":"https://github.com/acme/web-app/pull/42","state":"open","repo":"acme/web-app","number":42}`),
		cardInput(t, "table", 1, `{"caption":"Slowest tests","columns":["Test","Time"],"rows":[["TestRebuild","4.2s"],["TestAsks","2.9s"]]}`),
		cardInput(t, "chart", 1, `{"title":"Build time","summary":"Build time fell from 9 to 6 minutes.","spec":{"data":{"values":[{"day":"Mon","minutes":9},{"day":"Fri","minutes":6}]},"mark":"bar","encoding":{"x":{"field":"day","type":"ordinal"},"y":{"field":"minutes","type":"quantitative"}}}}`),
	}
	posted, err := annasAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "PR #42 is up; the build got faster.", Cards: &cards})
	if err != nil || posted.JSON201 == nil || posted.JSON201.Cards == nil {
		t.Fatalf("post with link, table and chart cards: %v %s", err, posted.Body)
	}
	want := []string{
		"Pull request acme/web-app#42: agent CLI (open)\n  https://github.com/acme/web-app/pull/42",
		"Slowest tests\n  Test         Time\n  -----------  ----\n  TestRebuild  4.2s\n  TestAsks     2.9s",
		"Chart: Build time\n  Build time fell from 9 to 6 minutes.",
	}
	thread, _ := anna.GetThreadWithResponse(ctx, posted.JSON201.Id, &client.GetThreadParams{})
	if thread.JSON200 == nil || thread.JSON200.Thread.Root.Cards == nil {
		t.Fatalf("get_thread: %s", thread.Body)
	}
	got := *thread.JSON200.Thread.Root.Cards
	for i, w := range want {
		if i >= len(got) || got[i].Text != w {
			t.Fatalf("card %d text:\n%v\nwant\n%s", i, got, w)
		}
	}
	chart, err := got[2].Data.AsChartCardV1()
	if err != nil || chart.Summary != "Build time fell from 9 to 6 minutes." || chart.Spec["mark"] != "bar" {
		t.Fatalf("the chart's data: %+v %v", chart, err)
	}

	remote := []client.CardInput{cardInput(t, "chart", 1, `{"summary":"s","spec":{"data":{"url":"https://example.test/data.csv"},"mark":"bar"}}`)}
	r, _ := annasAgent.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()},
		client.PostMessageRequest{Body: "A chart", Cards: &remote})
	if p := r.ApplicationproblemJSONDefault; r.StatusCode() != 422 || p == nil || p.Code != "invalid_card" || p.Errors == nil ||
		(*p.Errors)[0].Field != "/cards/0/data/spec/data/url" {
		t.Fatalf("a chart with remote data: %d %s", r.StatusCode(), r.Body)
	}
}
