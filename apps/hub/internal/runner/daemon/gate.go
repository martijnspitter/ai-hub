package daemon

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Usage limits (#340). Models share one quota per account, often a rolling 5-hour window, so one limited turn closes a
// gate for every new turn on the same harness and model; turns already running finish. A limited turn is not a
// failure: it waits inside its turn (its session reports `waiting` with the reason), then resumes the same session with
// a prompt to carry on. When the gate opens one turn goes first, a probe (a lead's if one waits); if it gets through the
// others follow, leads first, then sub-agents, then other wakes, each within the usual parallel and sub-agent slots; if
// it hits the limit again, everyone waits again. The base is here; pacing before the limit and a fallback model are
// not (the owner decides those separately).

// Classes of waiting turns, in the order they go when a gate opens.
const (
	classLead = iota
	classSubAgent
	classOther
	classes
)

// DefaultLimitWindow is how long a usage window lasts: a wait without a reset time is capped at its end.
const DefaultLimitWindow = 5 * time.Hour

// limitBackoff is the first wait when a harness gives no reset time: 15 minutes, doubled each time.
const limitBackoff = 15 * time.Minute

type gate struct {
	model     string
	started   time.Time // the first limited turn of this pause: the window ends a window later
	until     time.Time // the time to try again
	hits      int
	probing   bool // a probe turn is running
	cleared   bool // a probe got through: the waiting turns follow in order, then the gate goes
	waiting   [classes]int
	noticed   bool // the owner has been told of this pause
	stopWatch context.CancelFunc
}

func (g *gate) better(class int) bool {
	for c := 0; c < class; c++ {
		if g.waiting[c] > 0 {
			return true
		}
	}
	return false
}

func (g *gate) empty() int {
	n := 0
	for _, w := range g.waiting {
		n += w
	}
	return n
}

func (d *Daemon) now() time.Time {
	if d.cfg.Now != nil {
		return d.cfg.Now()
	}
	return time.Now()
}

func (d *Daemon) gateKey(model string) string {
	if model == "" {
		model = "default"
	}
	return d.cfg.Recipe.Harness + "/" + model
}

// kick wakes every turn waiting at a gate to look again.
func (d *Daemon) kick() {
	d.limits.mu.Lock()
	d.kickLocked()
	d.limits.mu.Unlock()
}

func (d *Daemon) kickLocked() {
	close(d.limits.changed)
	d.limits.changed = make(chan struct{})
}

// gateWait blocks until a turn of this class may start on the gate: at once when there is no gate. probe is true when
// this turn goes first after a limit and must report how it went (gateDone). onWait is told, before each wait, until
// when the gate is closed (zero while it only waits for the probe).
func (d *Daemon) gateWait(ctx context.Context, key string, class int, onWait func(until time.Time, probing bool)) (probe bool, err error) {
	registered := false
	var told time.Time
	for {
		d.limits.mu.Lock()
		g := d.limits.gates[key]
		if g == nil {
			d.limits.mu.Unlock()
			return false, nil
		}
		if !registered {
			g.waiting[class]++
			registered = true
		}
		now := d.now()
		if !now.Before(g.until) && !g.probing && !g.better(class) {
			g.waiting[class]--
			if !g.cleared {
				g.probing, probe = true, true
			}
			d.dropIfDone(key, g)
			d.kickLocked()
			d.limits.mu.Unlock()
			return probe, nil
		}
		until, probing, changed := g.until, !now.Before(g.until), d.limits.changed
		d.limits.mu.Unlock()
		if onWait != nil && !until.Equal(told) {
			told = until
			if probing {
				onWait(time.Time{}, true)
			} else {
				onWait(until, false)
			}
		}
		wait := d.cfg.LimitPoll
		if left := until.Sub(now); left > 0 && left < wait {
			wait = left + time.Millisecond
		}
		select {
		case <-ctx.Done():
			d.limits.mu.Lock()
			if g := d.limits.gates[key]; g != nil {
				g.waiting[class]--
				d.dropIfDone(key, g)
				d.kickLocked()
			}
			d.limits.mu.Unlock()
			return false, ctx.Err()
		case <-changed:
		case <-time.After(wait):
		}
	}
}

// dropIfDone removes a cleared gate once nobody waits at it. Call with gateMu held.
func (d *Daemon) dropIfDone(key string, g *gate) {
	if g.cleared && g.empty() == 0 {
		delete(d.limits.gates, key)
	}
}

type gateResult int

const (
	gateOK      gateResult = iota // the turn ran without hitting the limit
	gateLimited                   // it hit the limit
	gateAborted                   // it was stopped before it could tell
)

// gateDone reports how a turn went: a probe that got through opens the gate for the others, a limited turn closes it
// (again). It returns the gate's state when it was closed, for the owner's notice and the session's note.
func (d *Daemon) gateDone(key, model string, probe bool, res gateResult, lim Limit) (until time.Time, notice bool) {
	d.limits.mu.Lock()
	defer d.limits.mu.Unlock()
	g := d.limits.gates[key]
	switch res {
	case gateLimited:
		now := d.now()
		if g == nil || (g.cleared && g.empty() == 0) {
			g = &gate{model: model, started: now}
			d.limits.gates[key] = g
		}
		switch {
		case g.probing || (!now.Before(g.until)) || g.cleared:
			d.escalate(g, lim, now)
		case lim.Reset.After(g.until):
			g.until = lim.Reset // another turn hit it while it was closed: only a later reset matters
		}
		g.probing = false
		notice = !g.noticed
		g.noticed = true
		d.kickLocked()
		return g.until, notice
	case gateOK:
		if g != nil && probe {
			d.clearLocked(key, g)
		}
	case gateAborted:
		if g != nil && probe {
			g.probing = false
			d.kickLocked()
		}
	}
	return time.Time{}, false
}

// escalate closes the gate until the reset the harness gave, else 15 minutes, 30, an hour…, capped at the end of the
// window of the pause's first limited turn: the quota is back by then, so a limit after it starts a window anew.
func (d *Daemon) escalate(g *gate, lim Limit, now time.Time) {
	if g.cleared {
		g.cleared, g.hits, g.started, g.noticed = false, 0, now, false
	}
	if g.hits == 0 {
		g.started = now
	}
	if !lim.Reset.IsZero() {
		g.until = lim.Reset
		g.hits++
		return
	}
	end := g.started.Add(d.cfg.LimitWindow)
	if !end.After(now) {
		g.started, g.hits, end = now, 0, now.Add(d.cfg.LimitWindow)
	}
	until := now.Add(d.cfg.LimitBackoff << min(g.hits, 20))
	if until.After(end) {
		until = end
	}
	g.until = until
	g.hits++
}

// gateClear opens the gate: a probe got through (it finished, or ran a while without hitting the limit again).
func (d *Daemon) gateClear(key string, probe bool) {
	d.limits.mu.Lock()
	defer d.limits.mu.Unlock()
	if g := d.limits.gates[key]; g != nil && g.probing && probe {
		d.clearLocked(key, g)
	}
}

func (d *Daemon) clearLocked(key string, g *gate) {
	g.cleared, g.probing, g.until = true, false, time.Time{}
	if g.stopWatch != nil {
		g.stopWatch() // the owner's notice has done its job; it expires on its own
		g.stopWatch = nil
	}
	d.dropIfDone(key, g)
	d.kickLocked()
}

// holdState is the state and note a session's hold is renewed with: waiting, with the reason, while the daemon holds
// its turn at a gate; else working.
func (d *Daemon) holdState(sessionID string) (client.HoldThreadSessionRequestState, string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if note, ok := d.paused[sessionID]; ok {
		return client.HoldThreadSessionStateWaiting, note
	}
	return client.HoldThreadSessionStateWorking, ""
}

// limitNote is the session's note while it waits for a limit. resume_after is what a restarted daemon reads back
// (restoreLimits); the time shown first is for the owner's eyes.
func (d *Daemon) limitNote(model string, until time.Time, probing bool) string {
	if model == "" {
		model = "default"
	}
	if probing {
		return fmt.Sprintf("paused: usage limit on %s, waiting for the probe turn (model=%s)", model, model)
	}
	return fmt.Sprintf("paused: usage limit until %s (model=%s, resume_after=%s)", until.In(d.now().Location()).Format("15:04"), model, until.UTC().Format(time.RFC3339))
}

var noteModel, noteResume = regexp.MustCompile(`model=([^,)\s]+)`), regexp.MustCompile(`resume_after=(\S+?)\)`)

// execGated runs a turn behind the usage-limit gate. A turn that hits the limit isn't failed: its session waits (note
// and all) until the gate lets it through, then it is resumed with the prompt to carry on, until a run ends without
// hitting the limit. It returns what exec returns, and only fails on ctx ending (a stop, or the daemon stopping).
func (d *Daemon) execGated(ctx context.Context, sessionID, swarmID string, class int, t execTurn, log *slog.Logger) ([]string, error) {
	key := d.gateKey(t.model)
	cuts := 0 // consecutive connection cut-offs of this session's turn; a turn that isn't cut off ends the loop, which resets it
	for {
		// A lost connection (#572) holds every turn first, whatever the model: nothing starts into a dead network.
		err := d.connWait(ctx, class, func() { d.pauseForConnection(ctx, sessionID, log) })
		probe := false
		if err == nil {
			probe, err = d.gateWait(ctx, key, class, func(until time.Time, probing bool) {
				d.pauseForLimit(ctx, sessionID, d.limitNote(t.model, until, probing), log)
			})
		}
		d.mu.Lock()
		_, wasPaused := d.paused[sessionID]
		delete(d.paused, sessionID)
		d.mu.Unlock()
		if wasPaused {
			d.activityChanged()
		}
		if err != nil {
			if wasPaused {
				return nil, &pausedError{err}
			}
			return nil, err
		}
		if wasPaused {
			if _, err := d.hold(ctx, sessionID, client.HoldThreadSessionStateWorking); err != nil && ctx.Err() == nil {
				log.WarnContext(ctx, "couldn't mark the session as working again", "error", err)
			}
		}
		endGrace := d.watchProbe(ctx, key, probe)
		denied, err := d.exec(ctx, t)
		endGrace()
		lim, limited := asLimit(err)
		switch {
		case limited:
			if t.usage != nil {
				d.reportUsage(sessionID, swarmID, *t.usage, log)
				*t.usage = Usage{}
			}
			until, notice := d.gateDone(key, t.model, probe, gateLimited, lim)
			log.WarnContext(ctx, "the turn hit the usage limit; waiting", "until", until)
			if notice {
				d.noticeLimit(key, t.model, until)
			}
			t.resume, t.continuing = true, cutOffLimit
			continue
		case isConnLost(err):
			// Not a failure, and not the limit: the gate stays as it was (the turn says nothing about it) and the turn
			// waits for the connection, then resumes its session.
			d.gateDone(key, t.model, probe, gateAborted, Limit{})
			d.cutOffByConnectionLoop(ctx, sessionID, swarmID, &t, err, log)
			// Even when the hub answers at once (the model provider may not), the wait before resuming grows with each
			// consecutive cut-off: no resume every few seconds for as long as the outage lasts.
			wait := d.cfg.ResumeBackoff[min(cuts, len(d.cfg.ResumeBackoff)-1)]
			cuts++
			d.pauseForConnection(ctx, sessionID, log)
			d.cfg.ConnSleep(ctx, wait)
			continue
		case ctx.Err() != nil:
			d.gateDone(key, t.model, probe, gateAborted, Limit{})
		default:
			d.gateDone(key, t.model, probe, gateOK, Limit{})
		}
		return denied, err
	}
}

// pausedError is a turn that stopped while it waited for a usage limit (the owner stopped it, or the daemon did). When
// the daemon stops, its session is left waiting with its note: that is what a restart reads back (restoreLimits).
type pausedError struct{ err error }

func (e *pausedError) Error() string {
	return "stopped while waiting for a usage limit: " + e.err.Error()
}
func (e *pausedError) Unwrap() error { return e.err }

// limitGates are the usage-limit gates of the daemon (#340), by harness and model, with the one lock that guards them.
type limitGates struct {
	mu      sync.Mutex
	gates   map[string]*gate // while one is closed or lets its waiting turns through
	changed chan struct{}    // closed (and replaced) whenever a gate changes, to wake the turns waiting at one
}

func newLimitGates() limitGates {
	return limitGates{gates: map[string]*gate{}, changed: make(chan struct{})}
}

// turnClass is the class of a thread's turn: a lead's (its wake, or its own thread) goes first when a gate opens.
func (d *Daemon) turnClass(threadID string, leadWake bool) int {
	if leadWake {
		return classLead
	}
	if d.keys.isLeadThread(threadID) {
		return classLead
	}
	return classOther
}

// noticeLimit tells the owner once per pause (#340): an ask with the reason that expires at the reset, so it closes
// itself then. Within the window the answer is a courtesy (wait, or stop the swarms); a reset further away than the
// window (a weekly or monthly cap) is a real question, and "stop" ends the swarms at work. Failing to tell is logged
// and never stops the wait.
func (d *Daemon) noticeLimit(key, model string, until time.Time) {
	ctx, stop := context.WithCancel(d.baseCtx())
	d.limits.mu.Lock()
	if g := d.limits.gates[key]; g != nil {
		g.stopWatch = stop
	}
	d.limits.mu.Unlock()
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		defer stop()
		d.guard("ask owner", func() { d.askOwner(ctx, key, model, until) })
	}()
}

func (d *Daemon) askOwner(ctx context.Context, key, model string, until time.Time) {
	log := d.log.With("gate", key)
	now := d.now()
	me, err := d.cfg.API.GetMeWithResponse(ctx, &client.GetMeParams{})
	if err != nil || me.JSON200 == nil {
		if ctx.Err() == nil {
			log.WarnContext(ctx, "couldn't tell the owner about the usage limit: who am I?", "error", err)
		}
		return
	}
	if model == "" {
		model = "the default model"
	}
	at := until.In(now.Location()).Format("Mon 15:04")
	question := fmt.Sprintf("Your agent is paused until %s: usage limit on %s. It carries on by itself then. Answer stop to stop its swarms instead.", at, model)
	if until.Sub(now) > d.cfg.LimitWindow {
		question = fmt.Sprintf("Your agent hit a usage limit on %s that resets at %s, further away than the %s window. Wait for the reset, or stop its swarms?", model, until.In(now.Location()).Format("Mon 2 Jan 15:04"), d.cfg.LimitWindow)
	}
	expires := int(min(max(until.Sub(now), time.Minute), 30*24*time.Hour).Seconds())
	options := []string{"wait", "stop"}
	// The hub refuses an agent's ask for a person without its context (#609): this one is about a limit, no code.
	req := client.CreateAskRequest{
		Kind: client.CreateAskKindChoice, Question: question, For: []string{me.JSON200.User.Handle}, Options: &options, ExpiresIn: &expires,
		Context: &question,
		Analyses: &[]client.AskOptionAnalysis{
			{Option: "wait", Analysis: "The agent's sessions carry on by themselves when the limit resets. Nothing is lost; work is late by the wait."},
			{Option: "stop", Analysis: "The agent's swarms are stopped now. Sessions in them don't resume by themselves; start the work again when you want it."},
		},
		Recommendation: ptr("wait: the limit resets by itself and nothing is lost."),
		NoCodeReason:   ptr("A usage-limit notice: no code is involved."),
	}
	resp, err := d.cfg.API.CreateAskWithResponse(ctx, &client.CreateAskParams{IdempotencyKey: "limit-" + uuid.NewString()}, req)
	if err != nil || resp.JSON201 == nil {
		if ctx.Err() == nil {
			log.WarnContext(ctx, "couldn't tell the owner about the usage limit", "error", err)
		}
		return
	}
	ask := *resp.JSON201
	for ask.State == client.AskStateOpen {
		wait := 60
		r, err := d.cfg.API.GetAskWithResponse(ctx, ask.Id, &client.GetAskParams{Wait: &wait})
		if err != nil || r.JSON200 == nil {
			if ctx.Err() != nil {
				return
			}
			sleep(ctx, 5*time.Second)
			continue
		}
		ask = *r.JSON200
	}
	if ask.State == client.AskStateAnswered && ask.Answer != nil && strings.EqualFold(*ask.Answer, "stop") {
		log.InfoContext(ctx, "the owner answered stop: stopping the swarms at work")
		d.stopSwarmsAtWork(d.baseCtx())
	}
}

// stopSwarmsAtWork stops the agent's swarms that work: its sub-agents are stopped, and the lead isn't woken for them.
func (d *Daemon) stopSwarmsAtWork(ctx context.Context) {
	working := []client.SwarmState{client.SwarmStateWorking}
	resp, err := d.cfg.API.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{State: &working})
	if err != nil || resp.JSON200 == nil {
		return
	}
	for _, sw := range resp.JSON200.Data {
		if r, err := d.cfg.API.StopSwarmWithResponse(ctx, sw.Id, &client.StopSwarmParams{IdempotencyKey: uuid.NewString()}, client.StopSwarmJSONRequestBody{}); err != nil || r.JSON200 == nil {
			d.log.WarnContext(ctx, "couldn't stop the swarm", "swarm", sw.Id, "error", err)
		}
	}
}

// restoreLimits reads back the pauses a stopped daemon left on the hub: sessions of this harness that wait with a
// limit note carry resume_after, so a restart keeps waiting instead of trying at once (#340). One turn goes first
// after it, as ever.
func (d *Daemon) restoreLimits(ctx context.Context) {
	states := []client.ThreadSessionState{client.ThreadSessionStateWaiting}
	resp, err := d.cfg.API.ListThreadSessionsWithResponse(ctx, &client.ListThreadSessionsParams{State: &states})
	if err != nil || resp.JSON200 == nil {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't read back the usage-limit pauses; not waiting for any", "error", err)
		}
		return
	}
	now := d.now()
	for _, s := range resp.JSON200.Data {
		if s.Harness != d.cfg.Recipe.Harness || s.Note == nil || (s.RunnerId != nil && *s.RunnerId != d.cfg.RunnerID) {
			continue
		}
		until, model, ok := parseLimitNote(*s.Note)
		if !ok || !until.After(now) {
			continue
		}
		key := d.gateKey(model)
		d.limits.mu.Lock()
		g := d.limits.gates[key]
		if g == nil {
			g = &gate{model: model, started: now, hits: 1, noticed: true}
			d.limits.gates[key] = g
		}
		if until.After(g.until) {
			g.until = until
		}
		d.limits.mu.Unlock()
		d.log.InfoContext(ctx, "keeping a usage-limit pause from before the restart", "gate", key, "until", until)
	}
}

func parseLimitNote(note string) (until time.Time, model string, ok bool) {
	r := noteResume.FindStringSubmatch(note)
	if r == nil {
		return time.Time{}, "", false
	}
	until, err := time.Parse(time.RFC3339, r[1])
	if err != nil {
		return time.Time{}, "", false
	}
	if m := noteModel.FindStringSubmatch(note); m != nil && m[1] != "default" {
		model = m[1]
	}
	return until, model, true
}

func isConnLost(err error) bool { _, ok := asConnLost(err); return ok }

// pauseForConnection shows that the session waits for the connection: its note, kept by the hold renewals.
func (d *Daemon) pauseForConnection(ctx context.Context, sessionID string, log *slog.Logger) {
	d.mu.Lock()
	d.paused[sessionID] = connNote
	d.mu.Unlock()
	d.activityChanged()
	log.InfoContext(ctx, "waiting for the connection", "note", connNote)
	if _, err := d.holdWithNote(ctx, sessionID, client.HoldThreadSessionStateWaiting, connNote); err != nil && ctx.Err() == nil {
		log.InfoContext(ctx, "couldn't mark the session as waiting (the hub may be unreachable)", "error", err)
	}
}

// cutOffByConnectionLoop is what execGated does with a turn a lost connection cut off (#572): report what it used, start
// waiting for the hub, and set the turn up to resume its session (or to start again when its harness wrote nothing: the
// session may not exist).
func (d *Daemon) cutOffByConnectionLoop(ctx context.Context, sessionID, swarmID string, t *execTurn, err error, log *slog.Logger) {
	if t.usage != nil {
		d.reportUsage(sessionID, swarmID, *t.usage, log)
		*t.usage = Usage{}
	}
	cl, _ := asConnLost(err)
	log.WarnContext(ctx, "the turn was cut off by a lost connection; waiting for the hub", "error", err)
	d.connectionLost(cl.Error())
	if cl.nothing && !t.resume {
		t.continuing = notCutOff
		return
	}
	t.resume, t.continuing = true, cutOffConnection
}

// pauseForLimit shows that the session waits for a usage limit: its note, kept by the hold renewals.
func (d *Daemon) pauseForLimit(ctx context.Context, sessionID, note string, log *slog.Logger) {
	d.mu.Lock()
	d.paused[sessionID] = note
	d.mu.Unlock()
	d.activityChanged()
	log.InfoContext(ctx, "waiting for the usage limit", "note", note)
	if _, err := d.holdWithNote(ctx, sessionID, client.HoldThreadSessionStateWaiting, note); err != nil && ctx.Err() == nil {
		log.WarnContext(ctx, "couldn't mark the session as waiting", "error", err)
	}
}

// watchProbe, for the probe turn that goes first after a limit, opens the gate when it runs a while without hitting
// the limit again. The returned func ends the watch (the turn ended).
func (d *Daemon) watchProbe(ctx context.Context, key string, probe bool) (endGrace context.CancelFunc) {
	graceCtx, endGrace := context.WithCancel(ctx)
	if probe {
		d.wg.Add(1)
		go func() {
			defer d.wg.Done()
			select {
			case <-graceCtx.Done():
			case <-time.After(d.cfg.LimitProbeGrace):
				d.gateClear(key, true)
			}
		}()
	}
	return endGrace
}
