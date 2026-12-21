package daemon

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// claimed is the thread's session this process holds for a turn.
type claimed struct {
	session client.ThreadSession
	resume  bool   // an existing session: resume it; else start it
	home    Home   // the home it works in: a resumed session goes back to the one it started in (#518)
	repo    string // the repo it works in, as recorded on the session ("" for none)
}

// errBusy means another process holds the thread's session.
var errBusy = errors.New("the thread's session is held elsewhere")

// claim takes the thread's session for a turn: it resumes the open session when it runs on this harness, has been
// idle less than FreshFor and no other runner started it (its harness session is on that machine), and otherwise
// starts a new one (which ends the old one). A session resumes only in its own mode: work mode's rights never carry
// over to a talk turn, nor the other way round. Either way this process holds it until it releases it.
//
// The home comes from the repo cascade (pickHome); a resumed session keeps the repo it started with, so it goes back to
// the same repo's folder (#518). A thread whose repo no home has is refused (noCheckoutError) before a work session
// starts; a talk session (a command's too) works in the thread's scratch folder instead (#814, scratch.go).
func (d *Daemon) claim(ctx context.Context, threadID, channelID string, mode client.WakeMode) (claimed, error) {
	resp, err := d.cfg.API.ListThreadSessionsWithResponse(ctx, &client.ListThreadSessionsParams{ThreadId: &threadID})
	if err != nil {
		return claimed{}, err
	}
	if resp.JSON200 == nil {
		return claimed{}, problemError("list_thread_sessions", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if open := resp.JSON200.Data; len(open) > 0 {
		s := open[0]
		if s.Holder != nil && *s.Holder != d.cfg.Holder {
			return claimed{}, errBusy
		}
		otherRunner := s.RunnerId != nil && *s.RunnerId != d.cfg.RunnerID
		if s.Harness == d.cfg.Recipe.Harness && s.Mode == mode && d.now().Sub(s.UpdatedAt) < d.cfg.FreshFor && !otherRunner {
			home, repo, ok, err := d.sessionHome(ctx, s, threadID, channelID, mode)
			if err != nil {
				return d.startInScratch(ctx, err, threadID, mode)
			}
			if ok {
				held, err := d.hold(ctx, s.Id, client.HoldThreadSessionStateWorking)
				if err == nil {
					return claimed{session: held, resume: true, home: home, repo: repo}, nil
				}
				if !errors.Is(err, errEnded) {
					return claimed{}, err
				}
			}
		}
	}
	home, repo, err := d.pickHome(ctx, threadID, channelID)
	if err != nil {
		return d.startInScratch(ctx, err, threadID, mode)
	}
	return d.start(ctx, threadID, mode, home, repo)
}

// sessionHome is the home a resumed session goes back to: the one with the repo it started with. A session that
// started without a repo takes the cascade's pick. ok is false when this daemon has no home for it any more: it isn't
// resumed, its harness session is in a folder that isn't here.
func (d *Daemon) sessionHome(ctx context.Context, s client.ThreadSession, threadID, channelID string, mode client.WakeMode) (home Home, repo string, ok bool, err error) {
	if s.Repo != nil && *s.Repo != "" {
		home, ok = d.homeFor(*s.Repo)
		return home, *s.Repo, ok, nil
	}
	// A talk session that started in the thread's scratch folder (#814) goes back there: its harness session is in that
	// folder, and the clone isn't tried again for every turn (a new session after it went idle tries).
	if h, found, err := d.resumeScratch(ctx, threadID, channelID, mode); found || err != nil {
		return h, "", found, err
	}
	home, repo, err = d.pickHome(ctx, threadID, channelID)
	var none *noCheckoutError
	if errors.As(err, &none) {
		return Home{}, "", false, nil
	}
	return home, repo, err == nil, err
}

func (d *Daemon) start(ctx context.Context, threadID string, mode client.WakeMode, home Home, repo string) (claimed, error) {
	hold := int(d.cfg.Hold.Seconds())
	resp, err := d.cfg.API.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: uuid.NewString()},
		client.StartThreadSessionRequest{
			ThreadId: threadID, Harness: d.cfg.Recipe.Harness, ResumeId: uuid.NewString(), Mode: &mode,
			Holder: d.cfg.Holder, HoldSeconds: &hold, Repo: optional(repo),
		})
	if err != nil {
		return claimed{}, err
	}
	if resp.JSON201 == nil {
		if resp.StatusCode() == client.StatusConflict {
			return claimed{}, errBusy
		}
		return claimed{}, problemError("start_thread_session", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	held, err := d.hold(ctx, resp.JSON201.Id, client.HoldThreadSessionStateWorking)
	return claimed{session: held, home: home, repo: repo}, err
}

var errEnded = errors.New("the session has ended")

// optional is nil for "": a field the request leaves out.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// hold takes or renews this process's hold on the session and reports its state.
func (d *Daemon) hold(ctx context.Context, id string, state client.HoldThreadSessionRequestState) (client.ThreadSession, error) {
	return d.holdWithNote(ctx, id, state, "")
}

// holdWithNote is hold with a note on why the session is in this state, for its owner (#184). The hub redacts
// secret-looking values and truncates the note; "" sends none, which clears the previous one.
func (d *Daemon) holdWithNote(ctx context.Context, id string, state client.HoldThreadSessionRequestState, note string) (client.ThreadSession, error) {
	hold := int(d.cfg.Hold.Seconds())
	req := client.HoldThreadSessionRequest{Holder: d.cfg.Holder, State: state, HoldSeconds: &hold}
	if note != "" {
		req.Note = &note
	}
	resp, err := d.cfg.API.HoldThreadSessionWithResponse(ctx, id, &client.HoldThreadSessionParams{IdempotencyKey: uuid.NewString()}, req)
	if err != nil {
		return client.ThreadSession{}, err
	}
	if resp.JSON200 != nil {
		return *resp.JSON200, nil
	}
	if p := resp.ApplicationproblemJSONDefault; p != nil {
		switch p.Code {
		case "thread_session_held":
			return client.ThreadSession{}, errBusy
		case "thread_session_ended":
			return client.ThreadSession{}, errEnded
		}
	}
	return client.ThreadSession{}, problemError("hold_thread_session", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
}

// release gives up this process's hold, leaving the session idle or ended. It uses its own context: a turn
// cancelled by a shutdown still releases its session.
func (d *Daemon) release(id string, state client.ReleaseThreadSessionRequestState) {
	d.releaseWithReason(id, state, nil)
}

// turnFailedReason is how a failed turn's release says so (#279): the thread's readers are told the agent couldn't finish.
func turnFailedReason() *client.ThreadSessionEndReason {
	reason := client.ThreadSessionEndReasonTurnFailed
	return &reason
}

// releaseWithReason is release that also says why the session ended on its own (#286).
func (d *Daemon) releaseWithReason(id string, state client.ReleaseThreadSessionRequestState, reason *client.ThreadSessionEndReason) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	holder := d.cfg.Holder
	resp, err := d.cfg.API.ReleaseThreadSessionWithResponse(ctx, id, &client.ReleaseThreadSessionParams{IdempotencyKey: uuid.NewString()},
		client.ReleaseThreadSessionRequest{Holder: &holder, State: state, Reason: reason})
	if err == nil && resp.JSON200 == nil {
		err = problemError("release_thread_session", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if err != nil {
		d.log.Warn("couldn't release the session; its hold expires on its own", "session", id, "error", err)
	}
}

// runTurn claims the thread's session, runs the harness on it, keeps the hold alive while it runs, and releases
// it: idle after a turn, ended when a new session's first turn failed (the harness may never have created it).
func (d *Daemon) runTurn(ctx context.Context, threadID string, items []client.InboxItem, mode client.WakeMode, forOthers bool) (res outcome, err error) {
	var held *claimed
	defer func() {
		// A panic fails this turn, not the daemon: the session is released as for any failed turn.
		if p := recover(); p != nil {
			d.logPanic(ctx, "turn", p)
			if held != nil {
				d.finishFailed(*held, turnFailedReason())
			}
			res, err = turnFailed, fmt.Errorf("the turn panicked: %v", p)
		}
	}()
	return d.runTurnHeld(ctx, threadID, items, mode, forOthers, &held)
}

func (d *Daemon) runTurnHeld(ctx context.Context, threadID string, items []client.InboxItem, mode client.WakeMode, forOthers bool, held **claimed) (outcome, error) {
	latest := items[len(items)-1]
	c, err := d.claim(ctx, threadID, latest.ChannelId, mode)
	if errors.Is(err, errBusy) {
		return turnBusy, err
	}
	if err == nil {
		*held = &c
		d.fetchManaged(ctx, c.home) // a clone the daemon made is brought up to date before each turn (#603)
	}
	var failed *cloneError
	if errors.As(err, &failed) {
		// No access, no network: the thread is told why, the items are done (the next message tries again).
		d.log.InfoContext(ctx, "refusing the turn: couldn't clone the thread's repo", "thread", threadID, "repo", failed.repo, "reason", failed.reason)
		if _, isLeadWake := leadWakeHash(latest.Id); !isLeadWake {
			d.refuseClone(ctx, threadID, latest.Id, failed)
		}
		return turnDone, nil
	}
	var none *noCheckoutError
	if errors.As(err, &none) {
		// Don't guess: no session in the wrong folder. The thread is told, and the items are done (retrying changes nothing).
		if _, isLeadWake := leadWakeHash(latest.Id); isLeadWake {
			d.log.WarnContext(ctx, "not waking the lead: this runner has no checkout of its repo", "thread", threadID, "repo", none.repo)
		} else {
			d.log.InfoContext(ctx, "refusing the turn: this runner has no checkout of the thread's repo", "thread", threadID, "repo", none.repo)
			d.refuseThread(ctx, threadID, latest.Id, none)
		}
		return turnDone, nil
	}
	if err != nil {
		return turnFailed, err
	}
	// A runner gives the session a token of its own, bound to this turn's items (ADR-0034); a lead wake, which has no
	// inbox item, to the swarm whose sub-agent ended. The runner token never reaches the session.
	_, leadWake := leadWakeHash(latest.Id)
	tokenFile := d.cfg.TokenFile
	var tok *sessionToken
	if d.usesSessionTokens() {
		var itemIDs []string
		swarmID := ""
		if leadWake {
			d.mu.Lock()
			swarmID = d.wakeTold[threadID].Swarm
			d.mu.Unlock()
		} else {
			for _, it := range items {
				itemIDs = append(itemIDs, it.Id)
			}
		}
		for attempt := 0; ; attempt++ {
			tok, err = d.openSessionToken(ctx, c.session.Id, itemIDs, swarmID, "thread "+threadID)
			var refused *mintError
			if err == nil || !errors.As(err, &refused) || refused.Code != codeScopeNarrower || attempt > 0 {
				break
			}
			// The session's token is narrower than this turn warrants (the owner writes in a thread someone else's words
			// started): a session never gets a wider token, so it ends and a new session takes the turn (it catches up).
			d.log.InfoContext(ctx, "the turn is wider than the session's token; starting a new session", "session", c.session.Id)
			d.release(c.session.Id, client.ReleaseThreadSessionStateEnded)
			if c, err = d.start(ctx, threadID, mode, c.home, c.repo); err != nil {
				*held = nil
				return turnFailed, err
			}
			*held = &c
		}
		if err != nil {
			var refused *mintError
			switch {
			case leadWake && errors.As(err, &refused) && refused.Code == codeTriggerUnknown:
				// The hub's swarm record allows no lead wake (the swarm stopped, or one was already woken for these
				// sub-agents): nothing to do, and nothing to retry. Idle on purpose, not through finishFailed: this
				// isn't a failed turn, and the lead's session (which exists) must stay resumable.
				d.log.InfoContext(ctx, "the hub allows no lead wake for this swarm; not waking its lead", "session", c.session.Id)
				d.release(c.session.Id, client.ReleaseThreadSessionStateIdle)
				return turnDone, nil
			default:
				d.finishFailed(c, nil)
			}
			return turnFailed, err
		}
		defer tok.close()
		tokenFile = tok.file
	}
	s := c.session
	log := d.log.With("thread", threadID, "session", s.Id, "resume_id", s.ResumeId, "resume", c.resume, "mode", mode)
	dir, branch := c.home.Dir, ""
	if mode == client.WakeModeWork {
		if dir, branch, err = d.worktree(ctx, c.home, threadID); err != nil {
			d.finishFailed(c, turnFailedReason())
			return turnFailed, err
		}
	}
	queued := d.takeQueuedDuringTurn(items)
	answered := answeredAsks(items)
	anchored := anchoredMessages(items)
	log.InfoContext(ctx, "turn starting")

	// The owner may ask for the turn to stop (#191): the harness is cancelled, as when the daemon shuts down.
	turnCtx, cancelTurn := context.WithCancel(ctx)
	defer cancelTurn()
	var stopped atomic.Bool
	stopRenewing := d.renewHold(ctx, s.Id, threadID, log, func() { stopped.Store(true); cancelTurn() })
	defer stopRenewing()

	// A lead woken for its sub-agents (#195) gets its swarm's own key again, in a new window.
	var swarmKey, prompt string
	if hash, ok := leadWakeHash(latest.Id); ok {
		if swarmKey = d.keys.reopenSwarmKey(hash); swarmKey == "" {
			log.InfoContext(ctx, "the swarm is no longer at work; not waking its lead")
			d.release(s.Id, client.ReleaseThreadSessionStateIdle)
			return turnDone, nil
		}
		d.mu.Lock()
		told := d.wakeTold[threadID]
		d.mu.Unlock()
		prompt = d.cfg.Recipe.LeadWakePrompt(threadID, latest.ChannelId, branch, told.Swarm, told.Ended)
	} else {
		swarmKey = d.swarmKeyFor(mode, forOthers, threadID, latest.ChannelId)
	}
	d.keys.setLeadRepo(swarmKey, c.repo)
	var usage Usage
	var order *orderCheck
	byPerson := personTriggered(items, leadWake)
	if byPerson {
		order = d.startOrderCheck(s.ResumeId, threadID, items)
	}
	if d.cfg.BeforeHarness != nil {
		d.cfg.BeforeHarness(threadID)
	}
	denied, err := d.execGated(turnCtx, s.Id, "", d.turnClass(threadID, leadWake), execTurn{
		resume: c.resume, kind: d.promptKind(ctx, c.resume, threadID), sessionID: s.ResumeId, threadID: threadID, spaceID: latest.ChannelId, trigger: latest.MessageId,
		mode: mode, forOthers: forOthers, dir: dir, branch: branch, repo: c.repo, missing: c.home.missing, model: d.model(ctx, false), swarmKey: swarmKey, prompt: prompt,
		tokenFile: tokenFile, queued: queued, answered: answered, anchored: anchored, byPerson: byPerson,
		usage: &usage,
	}, log)
	d.reportUsage(s.Id, "", usage, log)
	if order != nil && ctx.Err() == nil {
		d.finishOrderCheck(order, s.Id, log)
	}
	d.keys.endSwarmKey(swarmKey) // a key is only good while its turn runs, however it ended
	tok.close()                  // so is the session's token (a nil one, with no runner, does nothing)
	stopRenewing()
	switch {
	case stopped.Load() && ctx.Err() == nil:
		log.InfoContext(ctx, "the owner stopped the turn")
		d.release(s.Id, client.ReleaseThreadSessionStateEnded)
		return turnStopped, nil
	case ctx.Err() != nil && errors.As(err, new(*pausedError)):
		// The daemon is stopping while the turn waits for a usage limit: the session stays waiting, with the time it
		// waits until in its note, for the next daemon to read back (its hold runs out on its own).
		log.InfoContext(ctx, "stopping while the turn waits for a usage limit; the session stays waiting")
		return turnFailed, err
	case err == nil && len(denied) > 0:
		// Work stalled on commands the owner's permission rules don't allow: leave the session waiting, so the owner
		// can see why, instead of idle.
		log.WarnContext(ctx, "the harness was denied commands in work mode; allow them in your own Claude settings, or opt in to bypassPermissions",
			"denied_count", len(denied), "denied_tools", deniedTools(denied))
		if _, herr := d.holdWithNote(ctx, s.Id, client.HoldThreadSessionStateWaiting, deniedNote(denied)); herr != nil {
			log.WarnContext(ctx, "couldn't mark the session as waiting", "error", herr)
		}
		return turnDone, nil
	case err == nil:
		d.release(s.Id, client.ReleaseThreadSessionStateIdle)
		return turnDone, nil
	default:
		d.finishFailed(c, turnFailedReason())
		if _, isLeadWake := leadWakeHash(latest.Id); !isLeadWake {
			d.tellTurnFailed(ctx, threadID, latest.Id, err)
		}
	}
	return turnFailed, err
}

// finishFailed releases the session of a turn that failed. A resumed session really exists in the harness, so it
// stays resumable (idle). A new session's first turn may never have created it (a failed worktree, token or
// harness start), and resuming an id the harness never saw fails every later attempt, so it ends.
func (d *Daemon) finishFailed(c claimed, reason *client.ThreadSessionEndReason) {
	state := client.ReleaseThreadSessionStateEnded
	if c.resume {
		state = client.ReleaseThreadSessionStateIdle
	}
	d.releaseWithReason(c.session.Id, state, reason)
}

// renewHold keeps this process's hold on the session while a turn runs, until the returned func is called. It also
// looks for the owner's request to stop the turn (every StopPoll, and in each renewal's answer) and calls onStop.
func (d *Daemon) renewHold(ctx context.Context, sessionID, threadID string, log *slog.Logger, onStop func()) (stop func()) {
	renewed, stop := context.WithCancel(ctx)
	go d.guard("renew hold", func() {
		tick := time.NewTicker(d.cfg.Hold / 3)
		defer tick.Stop()
		look := time.NewTicker(d.cfg.StopPoll)
		defer look.Stop()
		for {
			select {
			case <-renewed.Done():
				return
			case <-tick.C:
				state, note := d.holdState(sessionID)
				held, err := d.holdWithNote(renewed, sessionID, state, note)
				switch {
				case err == nil && held.StopRequested:
					onStop()
				case err != nil && renewed.Err() == nil:
					log.WarnContext(renewed, "couldn't renew the session's hold", "error", err)
				}
			case <-look.C:
				resp, err := d.cfg.API.ListThreadSessionsWithResponse(renewed, &client.ListThreadSessionsParams{ThreadId: &threadID})
				if err != nil || resp.JSON200 == nil {
					continue // the next look, or the next renewal, sees it
				}
				for _, s := range resp.JSON200.Data {
					if s.Id == sessionID && s.StopRequested {
						onStop()
					}
				}
			}
		}
	})
	return stop
}

// model is the model a turn runs on: the owner's setting for their agent (#191), else the daemon's flag, else the
// harness's own default. A hub that can't be asked leaves the flag.
func (d *Daemon) model(ctx context.Context, subAgent bool) string {
	fallback := d.cfg.Model
	if subAgent {
		fallback = d.cfg.SubAgentModel
	}
	resp, err := d.cfg.API.GetSwarmSettingsWithResponse(ctx, &client.GetSwarmSettingsParams{})
	if err != nil || resp.JSON200 == nil {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't read the agent's swarm settings; using the daemon's models", "error", err)
		}
		return fallback
	}
	if subAgent && resp.JSON200.SubAgentModel != "" {
		return resp.JSON200.SubAgentModel
	}
	if !subAgent && resp.JSON200.Model != "" {
		return resp.JSON200.Model
	}
	return fallback
}

// Usage is what a harness reports about a run, when it says: Claude Code's JSON output and pi's JSON event stream do.
// Numbers and a model identifier only (ADR-0012): never any text of the run. A nil number was not reported.
type Usage struct {
	Model            string // the model the harness says it ran on ("" when it doesn't say)
	CostUSD          *float64
	InputTokens      *int
	OutputTokens     *int
	CacheReadTokens  *int
	CacheWriteTokens *int
}

// hubEnv are the variables a woken session gets from the daemon instead of the daemon's environment.
var hubEnv = []string{"HUB_TOKEN", "HUB_TOKEN_FILE", "HUB_AS", "HUB_SERVER", "HUB_HARNESS", "HUB_SESSION_LABEL", "HUB_TRIGGER", "HUB_REPO", "HUB_SWARM_KEY", "HUB_COMMAND_CONTEXT_JSON"}

// execTurn is one turn of the harness.
type execTurn struct {
	resume    bool
	sessionID string // the harness's own session id
	threadID  string
	spaceID   string
	trigger   string // the message that woke it
	mode      client.WakeMode
	swarmKey  string // HUB_SWARM_KEY: only an owner's own work-mode turn gets one (#175); never in argv or logs
	forOthers bool   // work mode for someone else (a handoff, #173): always isolated, never with the owner's permission opt-in
	dir       string // where it runs: the home folder, or a work session's worktree
	branch    string // the worktree's branch; "" when it runs in the home folder
	repo      string // the repo it works in (HUB_REPO), a normalised remote; "" for none
	model     string // the model to run on; "" for the harness's own default
	tokenFile string // HUB_TOKEN_FILE: the session's own token (a runner), else the daemon's agent token file
	// A sub-agent's turn (#175) has its own prompt and label, and reports what it cost.
	prompt string
	queued bool // messages arrived during the previous turn: the prompt says to read them first (#367)
	// answered are the asks the turn's items answer (#341), by id: the prompt names them, never what they said.
	answered []string
	// anchored are the messages of the turn that point at a place in a diff (#444): the prompt carries the anchor and the rows around it.
	anchored []anchoredMessage
	kind     PromptKind // what the thread's history needs the prompt to say (#285)
	// byPerson: a person's message started the turn (#608): its prompt says to reply with the plan before acting, and
	// the daemon checks the order of the turn afterwards. False for a sub-agent, a lead wake, an agent's or an
	// integration's message; the reconnect and continue prompts never carry the rule.
	byPerson bool
	label    string
	usage    *Usage
	// commandContext is HUB_COMMAND_CONTEXT_JSON of a command's turn (ADR-0038): thread, message, invoker and arguments. Never the
	// prompt: that is in the argv, on this machine.
	commandContext string
	// missing is the thread's repo that this machine has no checkout of: the turn runs in a scratch folder and the prompt
	// says so (#814). "" for a turn in the repo's own folder.
	missing string
	// continuing resumes a session whose last turn was cut off (#340, #572): the prompt says why and to carry on.
	continuing cutOff
}

// cutOff is why a session's last turn was cut off.
type cutOff int

const (
	notCutOff        cutOff = iota
	cutOffLimit             // a usage limit (#340)
	cutOffConnection        // a lost connection (#572)
)

// exec runs one turn of the harness and returns the commands it was denied, when the harness says so. The session
// acts as the agent through the token file (never the token in argv or the prompt), and its replies say which
// harness and thread session answered. HUB_TRIGGER is the message that woke it: hub sends it with every write, so
// the loop guard counts from it (#95).
func (d *Daemon) exec(ctx context.Context, t execTurn) (denied []string, err error) {
	r := d.cfg.Recipe
	var args []string
	note := func(p string) string {
		p = r.WithNoCheckoutNote(p, t.missing)
		p = r.WithAnswersNote(p, t.answered)
		p = r.withAnchorsNote(p, t.anchored, t.threadID)
		if t.queued {
			return r.WithQueuedNote(p, t.threadID)
		}
		return p
	}
	switch t.continuing {
	case cutOffLimit:
		t.prompt = r.ContinuePrompt(t.threadID, t.spaceID)
	case cutOffConnection:
		t.prompt = r.ReconnectPrompt(t.threadID, t.spaceID)
	}
	if t.mode == client.WakeModeWork {
		prompt := t.prompt
		if prompt == "" {
			prompt = r.AgentWorkPrompt(t.threadID, t.spaceID, t.branch, t.kind)
			if t.byPerson {
				prompt = r.WorkPrompt(t.threadID, t.spaceID, t.branch, t.kind)
			}
		}
		// Only the owner's own work mode gets their permission opt-in; a handoff's work for someone else doesn't.
		permissionMode := d.cfg.ClaudePermissionMode
		if t.forOthers {
			permissionMode = ""
		}
		args = r.WorkArgs(t.resume, t.sessionID, note(prompt), permissionMode)
	} else {
		prompt := t.prompt
		if prompt == "" {
			prompt = r.AgentPrompt(t.threadID, t.spaceID, t.kind)
			if t.byPerson {
				prompt = r.Prompt(t.threadID, t.spaceID, t.kind)
			}
		}
		args = r.Args(t.resume, t.sessionID, note(prompt))
	}
	args = r.WithModel(args, t.model)
	label := t.label
	if label == "" {
		label = "thread " + t.threadID
	}
	tokenFile := t.tokenFile
	if tokenFile == "" {
		tokenFile = d.cfg.TokenFile
	}
	hubVars := []string{
		"HUB_SERVER=" + d.cfg.Server, "HUB_TOKEN_FILE=" + tokenFile, "HUB_HARNESS=" + r.Harness,
		"HUB_SESSION_LABEL=" + label, "HUB_TRIGGER=" + t.trigger,
	}
	if t.repo != "" {
		hubVars = append(hubVars, "HUB_REPO="+t.repo)
	}
	if t.swarmKey != "" {
		hubVars = append(hubVars, "HUB_SWARM_KEY="+t.swarmKey)
	}
	if t.commandContext != "" {
		hubVars = append(hubVars, "HUB_COMMAND_CONTEXT_JSON="+t.commandContext)
	}
	name, argv := r.Bin, args
	var env []string
	if d.isolated(string(t.mode), t.forOthers) {
		// Fail closed: a turn that must be isolated never runs without its sandbox.
		var cleanup func()
		var err error
		if name, argv, env, cleanup, err = d.isolate(t, args, hubVars); err != nil {
			return nil, fmt.Errorf("isolation (%s) failed, the turn was not run: %w", d.cfg.Isolation, err)
		}
		defer cleanup()
	} else {
		env = slices.DeleteFunc(slices.Clone(d.cfg.Env), func(kv string) bool {
			k, _, _ := strings.Cut(kv, "=")
			return slices.Contains(hubEnv, k)
		})
		env = append(env, hubVars...)
	}
	cmd := exec.CommandContext(ctx, name, argv...)
	cmd.Dir = t.dir
	cmd.Env = env
	stopGroup := runInOwnGroup(ctx, cmd)
	defer stopGroup()
	var out tail
	recentOut, recentErr := limitTail{size: 1 << 20}, limitTail{size: 16 << 10}
	result := r.readResult()
	cmd.Stdout, cmd.Stderr = io.MultiWriter(&out, &recentOut, result), io.MultiWriter(&out, &recentErr)
	d.sampleClock()
	sleptBefore := d.sleeps.Load()
	d.harnessRunning(1)
	runErr := cmd.Run()
	d.harnessRunning(-1)
	size := out.size()
	if t.usage != nil {
		// A turn that failed or was stopped used tokens too: report what the harness said before it ended.
		*t.usage = result.Usage()
	}
	if ctx.Err() == nil && r.Limit.ErrorText != nil {
		// The harness's own error text decides, never the tool output around it, and whatever the exit code: pi in
		// json mode exits 0 after a turn a 429 cut off. A turn the owner or the daemon's own stop cut short isn't a
		// limited turn, whatever its last words were.
		if text := r.Limit.ErrorText(recentOut.Bytes(), recentErr.Bytes(), runErr != nil); text != "" {
			if lim, ok := r.Limit.Classify(text, d.now()); ok {
				err := &harnessError{bin: r.Bin, err: errors.New("usage limit hit"), size: size, tail: out.String()}
				if runErr != nil {
					err.err = runErr
				}
				return nil, &limitError{Limit: lim, err: err}
			}
		}
	}
	if ctx.Err() == nil {
		if cause, lost := d.cutOffByConnection(ctx, r, recentOut.Bytes(), recentErr.Bytes(), runErr, sleptBefore); lost {
			err := &harnessError{bin: r.Bin, err: errors.New(cause), size: size, tail: out.String()}
			if runErr != nil {
				err.err = fmt.Errorf("%s: %w", cause, runErr)
			}
			return nil, &connLostError{err: err, nothing: size == 0}
		}
	}
	if ctx.Err() == nil && r.Limit.ErrorText != nil {
		// The harness ended the turn with an error of its own (pi's stopReason "error", Claude Code's is_error), and
		// maybe exited 0 as pi's json mode does: a failed turn, with the harness's words (#710).
		// Only its structured error event (failed=false): a failed turn's plain output may be anything a tool printed.
		if text := r.Limit.ErrorText(recentOut.Bytes(), recentErr.Bytes(), false); text != "" {
			return nil, &harnessError{bin: r.Bin, err: runErr, text: text, hint: r.SignIn.Hint(text), size: size, tail: out.String()}
		}
	}
	if runErr != nil {
		return nil, &harnessError{bin: r.Bin, err: runErr, size: size, tail: out.String()}
	}
	if t.mode == client.WakeModeWork {
		denied = result.Denials()
	}
	return denied, nil
}

// deniedTools are the distinct tool names of the denied commands ("Bash", "Write"), for the log: never the commands,
// whose arguments may hold a token (ADR-0012). The hub binary can't link the server's secret scanner (ADR-0031), so
// the daemon logs what can't carry a secret instead of scanning.
func deniedTools(denied []string) []string {
	var tools []string
	for _, c := range denied {
		tool, _, _ := strings.Cut(c, ": ")
		if !slices.Contains(tools, tool) {
			tools = append(tools, tool)
		}
	}
	return tools
}

// deniedNote is the session note for a turn that stalled on denied commands (#184). The commands may contain a token:
// the hub redacts secret-looking values and truncates the note before it keeps it (ADR-0012), so this only lists them.
func deniedNote(denied []string) string {
	const shown = 10
	lines := []string{"Waiting: the harness was denied these commands, allow them in your Claude settings:"}
	for i, c := range denied {
		if i == shown {
			lines = append(lines, fmt.Sprintf("… and %d more", len(denied)-shown))
			break
		}
		lines = append(lines, "- "+strings.Join(strings.Fields(c), " "))
	}
	return strings.Join(lines, "\n")
}

// tail keeps the last bytes written to it: a failed turn's output, for the log. The harness's stdout and stderr are
// copied by two goroutines that both write to it, so every method takes the lock.
type tail struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	total int // every byte written, not only the kept tail
}

const tailSize = 2048

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.total += len(p)
	t.buf.Write(p)
	if extra := t.buf.Len() - tailSize; extra > 0 {
		t.buf.Next(extra)
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(t.buf.String())
}

// size is every byte written so far.
func (t *tail) size() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.total
}

// promptKind is how the prompt starts a turn (#285): a resumed session keeps its context and reads what's new; a new
// session on a thread that already has replies catches up; a new session on a thread with only its root has nothing
// to catch up on. When the hub can't say how long the thread is, the session catches up: reading more is harmless.
func (d *Daemon) promptKind(ctx context.Context, resume bool, threadID string) PromptKind {
	if resume {
		return Resumed
	}
	one := 1
	resp, err := d.cfg.API.GetThreadWithResponse(ctx, threadID, &client.GetThreadParams{Limit: &one})
	if err != nil || resp.JSON200 == nil {
		return NewOnOngoing
	}
	if resp.JSON200.Thread.ReplyCount == 0 {
		return FirstWake
	}
	return NewOnOngoing
}

// takeQueuedDuringTurn reports whether any of the turn's items arrived while the thread's previous turn ran, and forgets them.
func (d *Daemon) takeQueuedDuringTurn(items []client.InboxItem) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	queued := false
	for _, it := range items {
		queued = queued || d.queuedDuringTurn[it.Id]
		delete(d.queuedDuringTurn, it.Id)
	}
	return queued
}

// answeredAsks are the asks the items answer (#341), each once, in arrival order. Several answers that arrive together
// are one wake. Only ids that really are ask ids are kept: they go into the prompt, text never does.
func answeredAsks(items []client.InboxItem) []string {
	var out []string
	for _, it := range items {
		a := it.Message.Answers
		if a == nil || slices.Contains(out, a.AskId) {
			continue
		}
		if _, err := kernel.ParseID("ask", a.AskId); err == nil {
			out = append(out, a.AskId)
		}
	}
	return out
}
