package server_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Search (#288): threads, scoped exactly like reading (ADR-0034 Amendment 1). The scope tests are the point: one per row
// of the issue's table, one that holds search to get_thread for every kind of caller, and counts that never include a
// thread the caller can't read.

func search(t *testing.T, c *client.ClientWithResponses, q string, limit ...int) []client.SearchHit {
	t.Helper()
	hits, _ := searchPage(t, c, q, nil, limit...)
	return hits
}

func searchPage(t *testing.T, c *client.ClientWithResponses, q string, after *string, limit ...int) ([]client.SearchHit, *string) {
	t.Helper()
	p := &client.SearchParams{Q: q, After: after}
	if len(limit) > 0 {
		p.Limit = &limit[0]
	}
	r, err := c.SearchWithResponse(context.Background(), p)
	if err != nil || r.JSON200 == nil {
		t.Fatalf("search %q: %v %d %s", q, err, r.StatusCode(), r.Body)
	}
	return r.JSON200.Data, r.JSON200.NextCursor
}

func threadIDs(hits []client.SearchHit) []string {
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.ThreadId
	}
	slices.Sort(out)
	return out
}

func wantThreads(t *testing.T, what string, hits []client.SearchHit, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := threadIDs(hits); !slices.Equal(got, want) {
		t.Fatalf("%s: found threads %v, want %v", what, got, want)
	}
}

// directPost posts a new thread in a direct conversation.
func directPost(t *testing.T, c *client.ClientWithResponses, conversation, body string) client.Message {
	t.Helper()
	r, err := c.PostDirectMessageWithResponse(context.Background(), conversation, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: body})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("post_direct_message: %v %s", err, r.Body)
	}
	return *r.JSON201
}

// searchWorld is the scope world with one thread of every kind, all saying "kestrel" next to something only that
// thread says.
type searchWorld struct {
	*scopeWorld
	chanT, ownerT, triggerT, bobCarolT client.Message
	briefThread                        string
	brief                              client.Message
}

func newSearchWorld(t *testing.T) *searchWorld {
	t.Helper()
	w := &searchWorld{scopeWorld: newScopeWorld(t)}
	w.chanT = post(t, w.bob, "ops", "kestrel in a channel")
	w.ownerT = directPost(t, w.anna, w.annaBobDM, "kestrel in the owner's DM with Bob")
	w.triggerT = directPost(t, w.carol, w.carolAgentDM, "kestrel in Carol's DM with Anna's agent")
	w.bobCarolT = directPost(t, w.bob, w.bobCarolDM, "kestrel between Bob and Carol")
	swarm := startSwarm(t, w.annasAgent, "Port the importer", nil)
	if r := addSubAgent(w.annasAgent, swarm.Id, "Port the CSV reader."); r.JSON201 == nil {
		t.Fatalf("add_sub_agent: %s", r.Body)
	}
	got, _ := w.annasAgent.GetSwarmWithResponse(context.Background(), swarm.Id, &client.GetSwarmParams{})
	w.briefThread = got.JSON200.SubAgents[0].ThreadId
	w.brief = reply(t, w.annasAgent, w.briefThread, "kestrel in the brief thread")
	return w
}

// Row 1: a person finds every channel and their own direct conversations, and nobody else's.
func TestSearchAPersonFindsChannelsAndTheirOwnDirectsOnly(t *testing.T) {
	t.Parallel()
	w := newSearchWorld(t)
	chans := []string{w.chanT.ThreadId}
	wantThreads(t, "Bob", search(t, w.bob, "kestrel"), append(chans, w.ownerT.ThreadId, w.bobCarolT.ThreadId)...)
	wantThreads(t, "Carol", search(t, w.carol, "kestrel"), append(chans, w.triggerT.ThreadId, w.bobCarolT.ThreadId)...)
	// Anna's unit includes her agent: the DM with Carol is in it. Her agent's brief thread is in the swarm channel.
	wantThreads(t, "Anna", search(t, w.anna, "kestrel"), append(chans, w.ownerT.ThreadId, w.triggerT.ThreadId, w.briefThread)...)
}

// Row 2: an agent in a turn its owner started finds what its owner's unit can.
func TestSearchAnOwnerTurnFindsTheOwnersUnitsThreads(t *testing.T) {
	t.Parallel()
	w := newSearchWorld(t)
	want := []string{w.chanT.ThreadId, w.ownerT.ThreadId, w.triggerT.ThreadId, w.briefThread}
	wantThreads(t, "an ordinary agent token", search(t, w.annasAgent, "kestrel"), want...)
	ownerTurn := w.sessionToken(t, "agent", w.woke.ThreadId, "")
	wantThreads(t, "an agent session token", search(t, ownerTurn, "kestrel"), want...)
}

// Row 3: in a turn someone else triggered, the agent finds what the agent and the trigger can both see.
func TestSearchATalkModeAgentNeverFindsItsOwnersDMs(t *testing.T) {
	t.Parallel()
	w := newSearchWorld(t)
	session := w.woken(t) // woken by Carol in #dev
	hits := search(t, session, "kestrel")
	// Channels, the direct conversation the trigger is in with the agent. Never the owner's DM with Bob (the trigger
	// isn't in it), never Bob and Carol's (the agent isn't in it), never the swarm channel's threads (Carol can't read them).
	wantThreads(t, "a thread token woken by Carol", hits, w.chanT.ThreadId, w.triggerT.ThreadId)
	if leaked := search(t, session, "salary"); len(leaked) != 0 {
		t.Fatalf("the owner's DM text was found through the agent: %+v", leaked)
	}
	if leaked := search(t, session, `"between us" OR "salary review" OR "Between Bob"`); len(leaked) != 0 {
		t.Fatalf("direct text found: %+v", leaked)
	}
	// Its own thread is always found, and so are the brief threads of swarms started from it.
	wantThreads(t, "its own thread", search(t, session, "migration"), w.woke.ThreadId)
	lead := w.sessionToken(t, "agent", w.woke.ThreadId, "")
	swarm := startSwarm(t, lead, "Look into it", nil)
	if r := addSubAgent(lead, swarm.Id, "Check the migration notes."); r.JSON201 == nil {
		t.Fatalf("add_sub_agent: %s", r.Body)
	}
	got, _ := lead.GetSwarmWithResponse(context.Background(), swarm.Id, &client.GetSwarmParams{})
	brief := got.JSON200.SubAgents[0].ThreadId
	reply(t, w.annasAgent, brief, "kestrel in a swarm started from the woken thread")
	wantThreads(t, "a swarm started from its thread", search(t, session, "kestrel"),
		w.chanT.ThreadId, w.triggerT.ThreadId, brief)
	// A session in another thread has none of that.
	elsewhere := w.sessionToken(t, "thread", w.elsewhere.ThreadId, w.bobMe.User.Id)
	wantThreads(t, "a session in #ops woken by Bob", search(t, elsewhere, "kestrel"), w.chanT.ThreadId, w.ownerT.ThreadId)
}

// Row 4: a sub-agent finds its brief thread, and nothing else.
func TestSearchASubAgentFindsItsBriefThreadOnly(t *testing.T) {
	t.Parallel()
	w := newSearchWorld(t)
	session := w.sessionToken(t, "brief", w.briefThread, "")
	wantThreads(t, "a brief token", search(t, session, "kestrel"), w.briefThread)
	if hits := search(t, session, "migration"); len(hits) != 0 {
		t.Fatalf("a channel thread found by a sub-agent: %+v", hits)
	}
}

// TestSearchUsesTheSameIntersection (ADR-0034 Amendment 1): for every kind of caller, a thread is found exactly when
// get_thread would show it: one predicate, two actors. A message in every thread says "zeta".
func TestSearchUsesTheSameIntersection(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newSearchWorld(t)
	threads := map[string]string{}
	for name, id := range map[string]string{
		"channel": w.chanT.ThreadId, "woke": w.woke.ThreadId, "elsewhere": w.elsewhere.ThreadId,
		"ownerDM": w.ownerT.ThreadId, "triggerDM": w.triggerT.ThreadId, "bobCarolDM": w.bobCarolT.ThreadId, "brief": w.briefThread,
	} {
		threads[name] = id
	}
	reply(t, w.annasAgent, w.briefThread, "zeta")
	for name, id := range threads {
		if name == "brief" {
			continue
		}
		body := "zeta in " + name
		switch name {
		case "ownerDM":
			reply(t, w.anna, id, body)
		case "triggerDM":
			reply(t, w.carol, id, body)
		case "bobCarolDM":
			reply(t, w.bob, id, body)
		default:
			reply(t, w.bob, id, body)
		}
	}
	callers := map[string]*client.ClientWithResponses{
		"anna": w.anna, "bob": w.bob, "carol": w.carol, "annas agent": w.annasAgent,
		"owner turn":          w.sessionToken(t, "agent", w.woke.ThreadId, ""),
		"woken by carol":      w.woken(t),
		"woken by bob":        w.sessionToken(t, "thread", w.elsewhere.ThreadId, w.bobMe.User.Id),
		"woken by anna":       w.sessionToken(t, "thread", w.woke.ThreadId, w.annaMe.User.Id),
		"brief":               w.sessionToken(t, "brief", w.briefThread, ""),
		"brief, other thread": w.sessionToken(t, "brief", w.elsewhere.ThreadId, ""),
	}
	for who, c := range callers {
		var readable []string
		for _, id := range threads {
			if r, _ := c.GetThreadWithResponse(ctx, id, &client.GetThreadParams{}); r.JSON200 != nil {
				readable = append(readable, id)
			}
		}
		hits := search(t, c, "zeta", 50)
		wantThreads(t, who+": search must find what get_thread reads", hits, readable...)
		for _, h := range hits { // counts and snippets are of readable threads only
			if h.MatchCount < 1 || !strings.Contains(h.Snippet, "<mark>zeta</mark>") {
				t.Fatalf("%s: %+v", who, h)
			}
		}
	}
}

// Counts never include a thread the caller can't read: limit 1 pages through exactly the readable threads, and
// match_count is of the thread's readable messages (a thread is one space: all or nothing).
func TestSearchCountsAndPagesNeverIncludeInvisibleThreads(t *testing.T) {
	t.Parallel()
	w := newSearchWorld(t)
	session := w.woken(t)
	var seen []client.SearchHit
	var after *string
	for page := 0; page < 5; page++ {
		hits, next := searchPage(t, session, "kestrel", after, 1)
		if len(hits) > 1 {
			t.Fatalf("limit 1 gave %d threads", len(hits))
		}
		seen = append(seen, hits...)
		if next == nil {
			break
		}
		after = next
	}
	wantThreads(t, "paged by one", seen, w.chanT.ThreadId, w.triggerT.ThreadId)
	// A page that has fewer matches than the limit says there is no next page (it isn't padded by hidden threads).
	if hits, next := searchPage(t, session, "kestrel", nil, 2); len(hits) != 2 || next != nil {
		t.Fatalf("a full page of exactly the readable threads has no next page: %d %v", len(hits), next)
	}
}

func TestSearchNeverFindsADeletedOrEditedAwayMessage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newSearchWorld(t)
	m := post(t, w.bob, "ops", "the quokka launch code is zebra-mango-42")
	keep := post(t, w.bob, "ops", "an unrelated thread about quokka facts")
	if hits := search(t, w.carol, "quokka"); len(hits) != 2 {
		t.Fatalf("before: %+v", hits)
	}
	if r, _ := w.bob.DeleteMessageWithResponse(ctx, m.Id, &client.DeleteMessageParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("delete: %s", r.Body)
	}
	wantThreads(t, "after the delete", search(t, w.carol, "quokka"), keep.ThreadId)
	if hits := search(t, w.carol, "zebra-mango-42"); len(hits) != 0 {
		t.Fatalf("the deleted code was found: %+v", hits)
	}
	// A reply that is edited is found by its new words, not its old.
	r := reply(t, w.bob, keep.ThreadId, "second opinion: wallaby")
	edited, _ := w.bob.EditMessageWithResponse(ctx, r.Id, &client.EditMessageParams{IfMatch: `"1"`, IdempotencyKey: key()}, client.EditMessageRequest{Body: ptr("second opinion: numbat")})
	if edited.JSON200 == nil {
		t.Fatalf("edit: %d %s", edited.StatusCode(), edited.Body)
	}
	if len(search(t, w.carol, "wallaby")) != 0 || len(search(t, w.carol, "numbat")) != 1 {
		t.Fatal("an edit changes what the message is found by")
	}
}

func TestSearchRefusesWhatItCannotMean(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newSearchWorld(t)
	for _, c := range []struct {
		q     string
		limit *int
		code  string
	}{
		{"after:yesterday", nil, "search_operator_invalid"},
		{"has:attachment", nil, "search_operator_invalid"},
		{"in:#", nil, "search_operator_invalid"},
		{"x", ptr(1000), ""},
	} {
		r, _ := w.bob.SearchWithResponse(ctx, &client.SearchParams{Q: c.q, Limit: c.limit})
		if r.JSON200 != nil || r.ApplicationproblemJSONDefault == nil || (c.code != "" && r.ApplicationproblemJSONDefault.Code != c.code) {
			t.Fatalf("%q: %d %s", c.q, r.StatusCode(), r.Body)
		}
		if r.StatusCode() != http.StatusUnprocessableEntity && r.StatusCode() != http.StatusBadRequest {
			t.Fatalf("%q: status %d", c.q, r.StatusCode())
		}
	}
	bad := "not-a-cursor"
	if r, _ := w.bob.SearchWithResponse(ctx, &client.SearchParams{Q: "kestrel", After: &bad}); r.JSON200 != nil {
		t.Fatalf("a bad cursor: %s", r.Body)
	}
}

func TestSearchRanksThenOrdersByRecencyAndPages(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	createChannel(t, anna, "dev")
	old := post(t, anna, "dev", "caching strategy: one mention")
	strong := post(t, anna, "dev", "caching caching caching, the caching layer")
	reply(t, anna, strong.ThreadId, "more on caching")
	post(t, anna, "dev", "unrelated")
	newer := post(t, anna, "dev", "caching strategy: one mention, later")
	code := post(t, anna, "dev", "```go\ncaching := true\n```")

	hits := search(t, anna, "caching")
	var order []string
	for _, h := range hits {
		order = append(order, h.ThreadId)
	}
	// strong has the most weight; equal prose matches order by latest activity; a code block counts least.
	want := []string{strong.ThreadId, newer.ThreadId, old.ThreadId, code.ThreadId}
	if !slices.Equal(order, want) {
		t.Fatalf("order %v, want %v", order, want)
	}
	if hits[0].MatchCount != 2 || hits[1].MatchCount != 1 || hits[0].ReplyCount != 1 || hits[0].State != "open" {
		t.Fatalf("hit fields: %+v", hits[0])
	}
	if hits[0].Space.Kind != "channel" || hits[0].Space.Name == nil || *hits[0].Space.Name != "dev" || hits[0].Title != "caching caching caching, the caching layer" {
		t.Fatalf("hit space and title: %+v", hits[0])
	}

	// Paged by two: the same order, no repeats, a last page without a cursor.
	var paged []string
	var after *string
	for i := 0; i < 5; i++ {
		page, next := searchPage(t, anna, "caching", after, 2)
		for _, h := range page {
			paged = append(paged, h.ThreadId)
		}
		if next == nil {
			break
		}
		after = next
	}
	if !slices.Equal(paged, want) {
		t.Fatalf("paged %v, want %v", paged, want)
	}
}

func TestSearchFindsWordsPhrasesAccentsCodesAndCards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	createChannel(t, anna, "dev")
	cafe := post(t, anna, "dev", "We meet at the Café on Friday to plan the migration of ENG-1234 and #238.")
	other := post(t, anna, "dev", "The plan for the migration is in parser.go, not here.")
	cards := []client.CardInput{cardInput(t, "facts", 1, prFacts)}
	r, _ := anna.PostMessageWithResponse(ctx, "dev", &client.PostMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "PR is up.", Cards: &cards})
	if r.JSON201 == nil {
		t.Fatalf("post with card: %s", r.Body)
	}
	card := *r.JSON201

	for _, c := range []struct {
		q    string
		want []string
	}{
		{"cafe", []string{cafe.ThreadId}},                 // accents ignored, both ways
		{"CAFÉ friday", []string{cafe.ThreadId}},          // case ignored, every word must match
		{`"plan the migration"`, []string{cafe.ThreadId}}, // a phrase keeps its order
		{`"migration plan"`, nil},                         // …and is not the words in any order
		{"plan migration", []string{cafe.ThreadId, other.ThreadId}},
		{"migration -friday", []string{other.ThreadId}}, // exclusion
		{"eng-1234", []string{cafe.ThreadId}},           // ids as written
		{"#238", []string{cafe.ThreadId}},
		{"parser.go", []string{other.ThreadId}},
		{cafe.Id, nil},                            // a message id is found where the text says it, not as the message's own id
		{"checks green", []string{card.ThreadId}}, // card text is indexed
		{"has:card", []string{card.ThreadId}},
		{"has:card green", []string{card.ThreadId}},
		{"in:#dev migration", []string{cafe.ThreadId, other.ThreadId}},
		{"in:#nowhere migration", nil},
		{"from:@anna parser", []string{other.ThreadId}},
		{"from:@bob parser", nil},
		{"from:@nobody parser", nil},
		{"after:2999-01-01 migration", nil},
		{"before:2999-01-01 migration", []string{cafe.ThreadId, other.ThreadId}},
		{"before:2000-01-01 migration", nil},
		{"is:open parser", []string{other.ThreadId}},
		{"is:closed parser", nil},
	} {
		wantThreads(t, c.q, search(t, anna, c.q), c.want...)
	}

	got := search(t, anna, "friday")[0]
	if !strings.Contains(got.Snippet, "<mark>Friday</mark>") || got.MessageId != cafe.Id {
		t.Fatalf("snippet %q for %s", got.Snippet, got.MessageId)
	}
	if got := search(t, anna, "ENG-1234")[0].Snippet; !strings.Contains(got, "<mark>ENG-1234</mark>") {
		t.Fatalf("a code is marked as written: %q", got)
	}
}

func TestReadAroundAMessageShowsTheRootAndAWindow(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	root := post(t, anna, "dev", "root")
	var ids []string
	for i := 1; i <= 20; i++ {
		ids = append(ids, reply(t, anna, root.ThreadId, "r"+string(rune('a'+i-1))).Id)
	}
	other := post(t, anna, "dev", "another thread")

	got := readThread(t, bob, root.ThreadId, client.GetThreadParams{Around: &ids[9], Context: ptr(2)})
	if want := []string{"root", "rh", "ri", "rj", "rk", "rl"}; !slices.Equal(bodies(got.Messages), want) {
		t.Fatalf("around r10: %v", bodies(got.Messages))
	}
	if got.Skipped == nil || *got.Skipped != 7 || got.SkippedAfter == nil || got.NextCursor == nil {
		t.Fatalf("skipped and cursors: %+v %v", got.Skipped, got.NextCursor)
	}
	// The gap is read with skipped_after, what follows with next_cursor.
	gap := readThread(t, bob, root.ThreadId, client.GetThreadParams{After: got.SkippedAfter, Limit: ptr(7)})
	if bodies(gap.Messages)[0] != "ra" || bodies(gap.Messages)[6] != "rg" {
		t.Fatalf("the gap: %v", bodies(gap.Messages))
	}
	rest := readThread(t, bob, root.ThreadId, client.GetThreadParams{After: got.NextCursor, Limit: ptr(1)})
	if bodies(rest.Messages)[0] != "rm" {
		t.Fatalf("after the window: %v", bodies(rest.Messages))
	}
	// Near the start and the end there is nothing skipped or left; the default is 3 around.
	start := readThread(t, bob, root.ThreadId, client.GetThreadParams{Around: &ids[0]})
	if want := []string{"root", "ra", "rb", "rc", "rd"}; !slices.Equal(bodies(start.Messages), want) || start.Skipped != nil {
		t.Fatalf("around the first reply: %v %v", bodies(start.Messages), start.Skipped)
	}
	end := readThread(t, bob, root.ThreadId, client.GetThreadParams{Around: &ids[19], Context: ptr(1)})
	if want := []string{"root", "rs", "rt"}; !slices.Equal(bodies(end.Messages), want) || end.NextCursor != nil {
		t.Fatalf("around the last reply: %v %v", bodies(end.Messages), end.NextCursor)
	}
	rootOnly := readThread(t, bob, root.ThreadId, client.GetThreadParams{Around: &root.Id, Context: ptr(1)})
	if want := []string{"root", "ra"}; !slices.Equal(bodies(rootOnly.Messages), want) {
		t.Fatalf("around the root: %v", bodies(rootOnly.Messages))
	}
	// A message of another thread is not "around" here; and the thread's visibility still holds.
	r, _ := bob.GetThreadWithResponse(context.Background(), root.ThreadId, &client.GetThreadParams{Around: &other.Id})
	if r.StatusCode() != http.StatusNotFound || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "message_not_in_thread" {
		t.Fatalf("a message of another thread: %d %s", r.StatusCode(), r.Body)
	}
}
