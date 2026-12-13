package daemon

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Watching a session live (#706). The daemon looks for viewers (Rex) on this machine when it starts and with every
// inventory report, and says which it found (can_open_views); no setting, no flag, nothing installed for the hub's sake.
// When the owner asks (open_session_view) it finds the request in its own list (list_runner_view_requests: only requests
// for sessions this runner ran, and only its runner token reads them), opens the view once and answers. What can fail
// here (no viewer any more, a malformed id, a failing rex) is logged and answered `failed` with a short sentence of the
// daemon's own; it never stops the daemon, and it never sends input to the harness.

// viewState is what the daemon knows about viewers, with its own lock.
type viewState struct {
	mu      sync.Mutex
	viewers []Viewer             // found at the last look
	handled map[string]time.Time // requests taken, by id, so one is opened once
}

// handledFor is how long a taken request is remembered: longer than the hub keeps one waiting.
const handledFor = 10 * time.Minute

// detectViewers looks for viewers on this machine and returns their names for the inventory; nil when this daemon has no
// way to look (Config.Viewers unset: the report keeps what it said before).
func (d *Daemon) detectViewers(ctx context.Context) *[]string {
	if d.cfg.Viewers == nil {
		return nil
	}
	found := d.cfg.Viewers(ctx)
	names := make([]string, 0, len(found))
	for _, v := range found {
		names = append(names, v.Name())
	}
	d.views.mu.Lock()
	d.views.viewers = found
	d.views.mu.Unlock()
	return &names
}

// viewer is the viewer of this name that was found at the last look.
func (d *Daemon) viewer(name string) Viewer {
	d.views.mu.Lock()
	defer d.views.mu.Unlock()
	for _, v := range d.views.viewers {
		if v.Name() == name {
			return v
		}
	}
	return nil
}

func (d *Daemon) hasViewers() bool {
	d.views.mu.Lock()
	defer d.views.mu.Unlock()
	return len(d.views.viewers) > 0
}

// take says whether this is the first time the daemon sees the request, and remembers it.
func (d *Daemon) takeView(id string) bool {
	d.views.mu.Lock()
	defer d.views.mu.Unlock()
	now := d.now()
	for k, at := range d.views.handled {
		if now.Sub(at) > handledFor {
			delete(d.views.handled, k)
		}
	}
	if _, seen := d.views.handled[id]; seen {
		return false
	}
	if d.views.handled == nil {
		d.views.handled = map[string]time.Time{}
	}
	d.views.handled[id] = now
	return true
}

// watchViews takes the owner's view requests until ctx ends. Without a viewer there is nothing to ask the hub for.
func (d *Daemon) watchViews(ctx context.Context) {
	if d.cfg.Viewers == nil || !d.placementsEnabled() {
		return
	}
	for ctx.Err() == nil {
		if d.hasViewers() {
			d.pollViews(ctx)
		}
		sleep(ctx, d.cfg.ViewPoll)
	}
}

func (d *Daemon) pollViews(ctx context.Context) {
	limit := 10
	resp, err := d.cfg.API.ListRunnerViewRequestsWithResponse(ctx, &client.ListRunnerViewRequestsParams{Limit: &limit})
	if err != nil || resp.JSON200 == nil {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't list the owner's view requests; retrying", "error", err)
		}
		return
	}
	for _, req := range resp.JSON200.Data {
		if req.State == client.SessionViewRequested && d.takeView(req.Id) {
			d.guard("open a view", func() { d.openView(ctx, req) })
		}
	}
}

// openView opens one request's view and answers it.
func (d *Daemon) openView(ctx context.Context, req client.SessionViewRequest) {
	log := d.log.With("view_request", req.Id, "session", req.SessionId, "viewer", req.Viewer)
	result, notice := client.ViewAnswerFailed, "The view couldn't be opened on this machine."
	defer func() { d.answerView(ctx, req.Id, result, notice, log) }()
	if _, err := kernel.ParseID("ses", req.SessionId); err != nil {
		log.WarnContext(ctx, "refused a view request with a malformed session id")
		notice = "The session id isn't valid."
		return
	}
	v := d.viewer(req.Viewer)
	if v == nil {
		log.WarnContext(ctx, "no such viewer on this machine any more")
		notice = "This machine has no " + shortName(req.Viewer) + " to open it in any more."
		return
	}
	out, err := v.Open(ctx, View{SessionID: req.SessionId, Label: viewLabel(d.threadTitle(ctx, req.ThreadId), req.SessionId)})
	if err != nil {
		log.WarnContext(ctx, "couldn't open a view of a session", "error", err)
		return
	}
	result, notice = client.ViewAnswerOpened, out.Notice
	if out.Focused {
		result = client.ViewAnswerFocused
	}
}

// answerView tells the hub what became of a request, on a context of its own: it is still told when the daemon stops.
func (d *Daemon) answerView(ctx context.Context, id string, result client.AnswerSessionViewRequestResult, notice string, log *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	resp, err := d.cfg.API.AnswerRunnerViewRequestWithResponse(ctx, id, &client.AnswerRunnerViewRequestParams{IdempotencyKey: "view-" + id + "-" + uuid.NewString()},
		client.AnswerSessionViewRequest{Result: result, Notice: &notice})
	if err == nil && resp.JSON200 == nil {
		err = problemError("answer_runner_view_request", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if err != nil {
		log.WarnContext(ctx, "couldn't answer a view request", "error", err)
	}
}

// threadTitle is the first line of the thread's root message, "" when the daemon can't read it.
func (d *Daemon) threadTitle(ctx context.Context, threadID *string) string {
	if threadID == nil || *threadID == "" {
		return ""
	}
	one := 1
	resp, err := d.cfg.API.GetThreadWithResponse(ctx, *threadID, &client.GetThreadParams{Limit: &one})
	if err != nil || resp.JSON200 == nil {
		return ""
	}
	return resp.JSON200.Thread.Root.Body
}

// shortName is a viewer's name as it reads in a sentence: only the known ones, so a request can't put text of its own in.
func shortName(name string) string {
	if slices.Contains([]string{ViewerRex}, name) {
		return "Rex"
	}
	return "viewer"
}
