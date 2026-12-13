package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Watching a session live (#706), the daemon's part, against a fake hub and a fake viewer: it never touches a real Rex.

const (
	goodSession = "ses_01jd7k6n9fexbr5q2w8y3zt4hd"
	otherThread = "msg_01jd7k6n9fexbr5q2w8y3zt4hq"
)

// fakeViewer records what it was asked to open; err makes it fail, panics makes it panic.
type fakeViewer struct {
	mu     sync.Mutex
	opened []View
	err    error
	panics bool
	focus  bool
}

func (f *fakeViewer) Name() string { return ViewerRex }

func (f *fakeViewer) Open(_ context.Context, v View) (ViewOutcome, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opened = append(f.opened, v)
	if f.panics {
		panic("the viewer blew up")
	}
	if f.err != nil {
		return ViewOutcome{}, f.err
	}
	return ViewOutcome{Focused: f.focus, Notice: "Opened in Rex: AI Hub"}, nil
}

func (f *fakeViewer) views() []View {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]View{}, f.opened...)
}

// fakeHub serves the daemon's three calls: the list of waiting requests (the same one every time, as the hub does until
// it is answered), the thread's title and the answers, which it records.
type fakeHub struct {
	mu       sync.Mutex
	requests []client.SessionViewRequest
	title    string
	answers  map[string]client.AnswerSessionViewRequest
}

func newViewDaemon(t *testing.T, viewers []Viewer, requests ...client.SessionViewRequest) (*Daemon, *fakeHub) {
	t.Helper()
	hub := &fakeHub{requests: requests, title: "Fix the flaky sync test\nsecond line", answers: map[string]client.AnswerSessionViewRequest{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hub.mu.Lock()
		defer hub.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/runners/me/view-requests":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": hub.requests, "next_cursor": nil})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/answer"):
			var body client.AnswerSessionViewRequest
			_ = json.NewDecoder(r.Body).Decode(&body)
			id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v1/runners/me/view-requests/"), "/answer")
			hub.answers[id] = body
			_ = json.NewEncoder(w).Encode(client.SessionViewRequest{Id: id, State: client.SessionViewOpened, Viewer: "rex", SessionId: goodSession, RequestedAt: time.Now()})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/threads/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"thread": map[string]any{"id": otherThread, "root": map[string]any{"body": hub.title}}, "messages": []any{}, "next_cursor": nil})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	api, err := client.NewClientWithResponses(srv.URL+"/v1", client.WithCredentials(client.Credentials{Token: "test"}))
	if err != nil {
		t.Fatal(err)
	}
	d := New(Config{
		API: api, Runner: &RunnerInventory{}, RunnerID: "run_1", ViewPoll: 10 * time.Millisecond,
		Viewers: func(context.Context) []Viewer { return viewers },
	})
	d.detectViewers(context.Background())
	return d, hub
}

func (h *fakeHub) answer(id string) (client.AnswerSessionViewRequest, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	a, ok := h.answers[id]
	return a, ok
}

func viewRequest(id, session string) client.SessionViewRequest {
	thread := otherThread
	return client.SessionViewRequest{Id: id, SessionId: session, ThreadId: &thread, Viewer: "rex", State: client.SessionViewRequested, RequestedAt: time.Now()}
}

// A request is opened once, however often the hub lists it before the answer lands, and the tab is labelled with the first
// line of the thread's root message.
func TestAViewRequestIsOpenedOncePerRequest(t *testing.T) {
	t.Parallel()
	v := &fakeViewer{focus: true}
	d, hub := newViewDaemon(t, []Viewer{v}, viewRequest("vwr_1", goodSession))
	for range 3 {
		d.pollViews(context.Background())
	}
	if got := v.views(); len(got) != 1 || got[0].SessionID != goodSession || got[0].Label != "Fix the flaky sync test" {
		t.Fatalf("opened: %+v", got)
	}
	if a, ok := hub.answer("vwr_1"); !ok || a.Result != client.ViewAnswerFocused || a.Notice == nil || *a.Notice != "Opened in Rex: AI Hub" {
		t.Fatalf("answer: %+v %v", a, ok)
	}
	// A second request is a second view.
	hub.mu.Lock()
	hub.requests = append(hub.requests, viewRequest("vwr_2", goodSession))
	hub.mu.Unlock()
	d.pollViews(context.Background())
	if got := v.views(); len(got) != 2 {
		t.Fatalf("a second request: %+v", got)
	}
}

// A failing or panicking viewer is answered `failed` with the daemon's own sentence (never the error's text, which may hold
// anything the viewer printed), and the daemon goes on with the next request.
func TestAFailingViewerIsReportedAndTheDaemonGoesOn(t *testing.T) {
	t.Parallel()
	for name, v := range map[string]*fakeViewer{
		"an error": {err: errors.New("rex run: exit status 1: /Users/anna/secret-path boom")},
		"a panic":  {panics: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d, hub := newViewDaemon(t, []Viewer{v}, viewRequest("vwr_1", goodSession), viewRequest("vwr_2", goodSession))
			d.pollViews(context.Background())
			for _, id := range []string{"vwr_1", "vwr_2"} {
				a, ok := hub.answer(id)
				if !ok || a.Result != client.ViewAnswerFailed || a.Notice == nil || strings.Contains(*a.Notice, "/Users") || strings.Contains(*a.Notice, "boom") {
					t.Fatalf("answer of %s: %+v %v", id, a, ok)
				}
			}
			if len(v.views()) != 2 {
				t.Fatalf("the second request wasn't tried: %+v", v.views())
			}
		})
	}
}

// A malformed session id never reaches the viewer, whatever the hub says; the request is answered failed.
func TestAMalformedSessionIdIsRefused(t *testing.T) {
	t.Parallel()
	v := &fakeViewer{}
	bad := []string{"ses_x", "ses_01jd7k6n9fexbr5q2w8y3zt4hd; rm", "--follow", "../ses_01jd7k6n9fexbr5q2w8y3zt4hd", "thr_01jd7k6n9fexbr5q2w8y3zt4hd", "", goodSession + "\n"}
	var reqs []client.SessionViewRequest
	for i, s := range bad {
		reqs = append(reqs, viewRequest("vwr_bad"+string(rune('a'+i)), s))
	}
	d, hub := newViewDaemon(t, []Viewer{v}, reqs...)
	d.pollViews(context.Background())
	if got := v.views(); len(got) != 0 {
		t.Fatalf("the viewer was asked to open %+v", got)
	}
	for _, r := range reqs {
		if a, ok := hub.answer(r.Id); !ok || a.Result != client.ViewAnswerFailed {
			t.Errorf("answer of %q: %+v %v", r.SessionId, a, ok)
		}
	}
}

// A viewer that went away since the request was made (Rex quit) is answered failed, and nothing is opened.
func TestARequestForAViewerThatIsGoneIsAnsweredFailed(t *testing.T) {
	t.Parallel()
	v := &fakeViewer{}
	d, hub := newViewDaemon(t, []Viewer{v}, viewRequest("vwr_1", goodSession))
	d.cfg.Viewers = func(context.Context) []Viewer { return nil }
	d.detectViewers(context.Background()) // the next inventory report: no viewer
	if d.hasViewers() {
		t.Fatal("still has viewers")
	}
	d.pollViews(context.Background())
	if a, ok := hub.answer("vwr_1"); !ok || a.Result != client.ViewAnswerFailed || len(v.views()) != 0 {
		t.Fatalf("answer %+v %v, opened %+v", a, ok, v.views())
	}
}

// The inventory says which viewers the daemon found, and none when there is none; a daemon with no way to look says nothing.
func TestTheInventoryNamesTheViewersFound(t *testing.T) {
	t.Parallel()
	d, _ := newViewDaemon(t, []Viewer{&fakeViewer{}})
	if got := d.detectViewers(context.Background()); got == nil || len(*got) != 1 || (*got)[0] != "rex" {
		t.Fatalf("with rex: %v", got)
	}
	d.cfg.Viewers = func(context.Context) []Viewer { return nil }
	if got := d.detectViewers(context.Background()); got == nil || len(*got) != 0 {
		t.Fatalf("without: %v", got)
	}
	d.cfg.Viewers = nil
	if got := d.detectViewers(context.Background()); got != nil {
		t.Fatalf("a daemon that can't look: %v", got)
	}
}

// Without a viewer the daemon doesn't ask the hub for requests at all.
func TestWithoutAViewerTheDaemonDoesNotPoll(t *testing.T) {
	t.Parallel()
	d, hub := newViewDaemon(t, nil, viewRequest("vwr_1", goodSession))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	d.watchViews(ctx)
	if _, ok := hub.answer("vwr_1"); ok {
		t.Fatal("answered with no viewer")
	}
}

// A tab's label is the thread's first line made safe for a terminal, and capped.
func TestTheTabLabelIsTheThreadTitleMadeSafe(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"Fix the flaky sync test\nmore":       "Fix the flaky sync test",
		"  spaced   out  ":                    "spaced out",
		"red \x1b[31mteam\x1b[0m":             "red <U+001B>[31mteam<U+001B>[0m",
		"":                                    goodSession,
		strings.Repeat("é", 200):              strings.Repeat("é", viewLabelMax-1) + "…",
		"\u202eevil":                          "<U+202E>evil",
		"--label=-x":                          "--label=-x", // an option-looking title is a value: it is passed as --label=<title>
		"title with 'quotes' and \"doubles\"": "title with 'quotes' and \"doubles\"",
	} {
		if got := viewLabel(in, goodSession); got != want {
			t.Errorf("viewLabel(%q) = %q, want %q", in, got, want)
		}
	}
}
