package daemon

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Sub-agents (#175): a swarm's sub-agents are sessions of the agent, run here in their own worktrees on the
// sub-agent model. The daemon looks for requested ones, takes them (one process wins), runs each until the harness
// exits, and stops those the lead asked to stop. A sub-agent is the agent's own session, not an actor: nobody can
// mention or wake it.

// watchSwarms takes the agent's requested sub-agents and stops those that must stop, until ctx ends.
func (d *Daemon) watchSwarms(ctx context.Context) {
	for ctx.Err() == nil {
		d.pollSwarms(ctx)
		sleep(ctx, d.cfg.SwarmPoll)
	}
}

func subAgentKey(swarmID string, number int) string { return swarmID + "/" + strconv.Itoa(number) }

func (d *Daemon) pollSwarms(ctx context.Context) {
	listedAt := d.now()
	working := []client.SwarmState{client.SwarmStateWorking}
	resp, err := d.cfg.API.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{State: &working})
	if err != nil || resp.JSON200 == nil {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't list the agent's swarms; retrying", "error", err)
		}
		return
	}
	live := map[string]bool{}
	for _, sw := range resp.JSON200.Data {
		live[sw.KeyHash] = true
	}
	stopped := d.keys.setLive(live)
	d.keys.forgetStoppedSwarms(live, listedAt)
	if stopped {
		// A swarm stopped: its sub-agents' worktrees may be done with, on whatever branch they switched to (#195).
		d.cleanWorktrees(ctx)
	}
	limit := 0 // how many may run here, asked once per pass and only when a sub-agent waits
	for _, sw := range resp.JSON200.Data {
		for _, sub := range sw.SubAgents {
			if sub.State != client.SubAgentStateRequested {
				continue
			}
			if !d.keys.swarmKeyValidFor(sw.KeyHash, sub.CreatedAt) {
				d.refuseSwarm(ctx, sw, sub)
				continue
			}
			if limit == 0 {
				limit = d.subAgentLimit(ctx)
			}
			d.takeSubAgent(ctx, sw, sub, limit)
		}
	}
	d.stopSubAgents(ctx)
}

// refuseSwarm refuses a sub-agent of a swarm whose key this daemon never issued (a forged key, or a swarm started
// from elsewhere): nothing runs, the sub-agent fails with the reason and the swarm stops.
func (d *Daemon) refuseSwarm(ctx context.Context, sw client.Swarm, sub client.SubAgent) {
	log := d.log.With("swarm", sw.Id, "sub_agent", sub.Number)
	log.WarnContext(ctx, "refusing a sub-agent: its swarm wasn't requested by an owner work-mode turn of this daemon while it ran")
	taken, err := d.cfg.API.StartSubAgentWithResponse(ctx, sw.Id, sub.Number, &client.StartSubAgentParams{IdempotencyKey: uuid.NewString()})
	if err != nil || taken.JSON200 == nil {
		return // someone else has it; try again next poll if it is still requested
	}
	d.finishSubAgent(sw.Id, sub.Number, client.SubAgentEndStateFailed, Usage{}, "refused: the swarm key wasn't issued by this daemon, or the sub-agent was requested after its turn ended", log)
	stopped, err := d.cfg.API.StopSwarmWithResponse(ctx, sw.Id, &client.StopSwarmParams{IdempotencyKey: uuid.NewString()}, client.StopSwarmJSONRequestBody{})
	if err != nil || stopped.JSON200 == nil {
		log.WarnContext(ctx, "couldn't stop the refused swarm", "error", err)
	}
}

// subAgentSlots is how many sub-agents run on this machine, and the last limit the owner's setting gave (#770). The
// daemon's mu guards it.
type subAgentSlots struct {
	running   int // running here, or being taken
	lastLimit int // for when the hub can't be asked
}

// defaultSubAgentLimit is how many sub-agents run at once here while the owner has chosen no number and the hub can't be
// asked: the hub's default for the setting (#770).
const defaultSubAgentLimit = 4

// subAgentLimit is how many sub-agents may run at once on this machine (#770): --max-sub-agents when it was given, else
// the owner's swarm setting (get_swarm_settings, read as the models are, so raising it in the web takes effect on the
// next poll). A hub that can't be asked leaves the last number it gave, else 4.
func (d *Daemon) subAgentLimit(ctx context.Context) int {
	if d.cfg.MaxSubAgents > 0 {
		return d.cfg.MaxSubAgents
	}
	resp, err := d.cfg.API.GetSwarmSettingsWithResponse(ctx, &client.GetSwarmSettingsParams{})
	d.mu.Lock()
	defer d.mu.Unlock()
	if err != nil || resp.JSON200 == nil || resp.JSON200.MaxSubAgents < 1 {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't read the agent's swarm settings; keeping the last number of sub-agents", "error", err, "limit", max(d.subs.lastLimit, defaultSubAgentLimit))
		}
		return max(d.subs.lastLimit, defaultSubAgentLimit)
	}
	d.subs.lastLimit = resp.JSON200.MaxSubAgents
	return d.subs.lastLimit
}

// reserveSubAgent takes a place for one more sub-agent here, or reports that limit already run.
func (d *Daemon) reserveSubAgent(limit int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.subs.running >= limit {
		return false
	}
	d.subs.running++
	return true
}

func (d *Daemon) releaseSubAgent() {
	d.mu.Lock()
	d.subs.running--
	d.mu.Unlock()
}

// takeSubAgent starts the sub-agent here when there is room (limit run at most) and no other process took it first.
func (d *Daemon) takeSubAgent(ctx context.Context, sw client.Swarm, sub client.SubAgent, limit int) {
	if !d.reserveSubAgent(limit) {
		return // enough sub-agents run here: it stays requested
	}
	taken, err := d.cfg.API.StartSubAgentWithResponse(ctx, sw.Id, sub.Number, &client.StartSubAgentParams{IdempotencyKey: uuid.NewString()})
	if err != nil || taken.JSON200 == nil {
		d.releaseSubAgent()
		if err != nil && ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't take a sub-agent", "swarm", sw.Id, "number", sub.Number, "error", err)
		}
		return // another process took it, or the lead stopped it
	}
	runCtx, cancel := context.WithCancel(ctx)
	d.mu.Lock()
	d.subAgents[subAgentKey(sw.Id, sub.Number)] = cancel
	d.mu.Unlock()
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		defer d.releaseSubAgent()
		d.guard("sub-agent", func() { d.runSubAgent(ctx, runCtx, sw, sub) })
	}()
}

// stopSubAgents cancels the sub-agents running here whose lead asked them to stop (their swarm stopped, or they did).
func (d *Daemon) stopSubAgents(ctx context.Context) {
	d.mu.Lock()
	running := make(map[string]context.CancelFunc, len(d.subAgents))
	for k, cancel := range d.subAgents {
		running[k] = cancel
	}
	d.mu.Unlock()
	swarms := map[string]client.Swarm{}
	for key, cancel := range running {
		swarmID, _, _ := strings.Cut(key, "/")
		sw, ok := swarms[swarmID]
		if !ok {
			resp, err := d.cfg.API.GetSwarmWithResponse(ctx, swarmID, &client.GetSwarmParams{})
			if err != nil || resp.JSON200 == nil {
				continue
			}
			sw = *resp.JSON200
			swarms[swarmID] = sw
		}
		for _, sub := range sw.SubAgents {
			if subAgentKey(sw.Id, sub.Number) == key && (sub.State == client.SubAgentStateStopping || sub.State == client.SubAgentStateStopped) {
				d.log.InfoContext(ctx, "stopping a sub-agent", "swarm", sw.Id, "number", sub.Number)
				cancel()
			}
		}
	}
}

// runSubAgent runs the sub-agent's harness in its own worktree until it exits, then reports how it ended. runCtx is
// cancelled when the lead stops it, ctx when the daemon itself stops.
func (d *Daemon) runSubAgent(ctx, runCtx context.Context, sw client.Swarm, sub client.SubAgent) {
	key := subAgentKey(sw.Id, sub.Number)
	log := d.log.With("swarm", sw.Id, "sub_agent", sub.Number, "thread", sub.ThreadId)
	defer func() {
		d.mu.Lock()
		delete(d.subAgents, key)
		d.mu.Unlock()
	}()
	state, usage := client.SubAgentEndStateFailed, Usage{}
	reported := false
	report := func() {
		if !reported {
			reported = true
			d.finishSubAgent(sw.Id, sub.Number, state, usage, "", log)
		}
	}
	defer report()

	// A stop that arrives while the sub-agent is still starting (its session, its worktree) is a stop, not a failure.
	stoppedEarly := func() bool { return runCtx.Err() != nil && ctx.Err() == nil }
	// The stop may be on the hub before the daemon's next poll has cancelled runCtx: a session start the hub refuses
	// because the sub-agent is stopping (403 mode_not_granted) is the stop too, not a failure.
	stopRequested := func() bool { return stoppedEarly() || d.stopRequested(ctx, sw.Id, sub.Number) }
	if d.cfg.BeforeSubAgentSession != nil {
		d.cfg.BeforeSubAgentSession()
	}
	// A sub-agent works in the repo its lead does (#518): a worktree of that repo's home.
	e, _ := d.keys.entry(sw.KeyHash)
	repo := e.Repo
	home, ok := d.homeFor(repo)
	if !ok {
		log.ErrorContext(ctx, "this runner has no checkout of the swarm's repo", "repo", repo)
		return
	}
	if repo == "" {
		repo = home.repo()
	}
	c, err := d.start(runCtx, sub.ThreadId, client.WakeModeWork, home, repo)
	if err != nil {
		if stopRequested() {
			state = client.SubAgentEndStateStopped
			return
		}
		log.ErrorContext(ctx, "couldn't start the sub-agent's session", "error", err)
		return
	}
	if d.cfg.BeforeSubAgentWorktree != nil {
		d.cfg.BeforeSubAgentWorktree()
	}
	dir, branch, err := d.worktree(runCtx, home, sub.ThreadId)
	if err != nil {
		d.release(c.session.Id, client.ReleaseThreadSessionStateEnded)
		if stopRequested() {
			state = client.SubAgentEndStateStopped
			return
		}
		log.ErrorContext(ctx, "couldn't make the sub-agent's worktree", "error", err)
		return
	}
	if stoppedEarly() {
		d.release(c.session.Id, client.ReleaseThreadSessionStateEnded)
		state = client.SubAgentEndStateStopped
		return
	}
	model := d.model(runCtx, true)
	log.InfoContext(ctx, "sub-agent starting", "session", c.session.Id, "model", model)
	// The owner may stop its session from the web as well as through the lead (#191).
	subCtx, stopSub := context.WithCancel(runCtx)
	defer stopSub()
	stopRenewing := d.renewHold(runCtx, c.session.Id, sub.ThreadId, log, stopSub)
	label := "sub-agent " + strconv.Itoa(sub.Number)
	tokenFile := d.cfg.TokenFile
	var subToken *sessionToken
	if d.usesSessionTokens() {
		// A sub-agent's token is `brief`: its brief thread. It needs no items.
		tok, terr := d.openSessionToken(runCtx, c.session.Id, nil, "", label)
		if terr != nil {
			stopRenewing()
			d.release(c.session.Id, client.ReleaseThreadSessionStateEnded)
			log.ErrorContext(ctx, "couldn't mint the sub-agent's session token", "error", terr)
			return
		}
		subToken, tokenFile = tok, tok.file
	}
	_, err = d.execGated(subCtx, c.session.Id, sw.Id, classSubAgent, execTurn{
		tokenFile: tokenFile,
		sessionID: c.session.ResumeId, threadID: sub.ThreadId, spaceID: sw.ChannelId, trigger: sub.ThreadId, mode: client.WakeModeWork,
		dir: dir, branch: branch, repo: repo, model: model, label: label, usage: &usage,
		prompt: d.cfg.Recipe.SubAgentPrompt(label, sub.ThreadId, sw.ChannelId, branch),
	}, log)
	d.reportUsage(c.session.Id, sw.Id, usage, log)
	stopRenewing()
	subToken.close()
	d.release(c.session.Id, client.ReleaseThreadSessionStateEnded)
	switch {
	case err == nil:
		state = client.SubAgentEndStateDone
	case (runCtx.Err() != nil || subCtx.Err() != nil) && ctx.Err() == nil:
		state = client.SubAgentEndStateStopped // the lead or the owner stopped it
	default:
		log.WarnContext(ctx, "the sub-agent failed", "error", err)
	}
	d.cleanWorktrees(context.WithoutCancel(ctx))
	if (state == client.SubAgentEndStateDone || state == client.SubAgentEndStateFailed) && ctx.Err() == nil {
		// The hub must know the sub-agent ended before the lead is woken: the wake's token is minted from the swarm
		// record, which refuses a wake for a sub-agent not yet done (the wake would be lost, nothing retries it).
		report()
		end := EndedSubAgent{Number: sub.Number, Thread: sub.ThreadId, How: d.howEnded(ctx, sub.ThreadId, state)}
		d.wakeLead(ctx, sw.Id, sw.KeyHash, end, log)
	}
}

// stopRequested says whether the hub has the sub-agent stopping or stopped.
func (d *Daemon) stopRequested(ctx context.Context, swarmID string, number int) bool {
	resp, err := d.cfg.API.GetSwarmWithResponse(ctx, swarmID, &client.GetSwarmParams{})
	if err != nil || resp.JSON200 == nil {
		return false
	}
	for _, sub := range resp.JSON200.SubAgents {
		if sub.Number == number {
			return sub.State == client.SubAgentStateStopping || sub.State == client.SubAgentStateStopped
		}
	}
	return false
}

// finishSubAgent reports how a sub-agent ended, on its own context: a sub-agent that ended because the daemon itself
// stops still reports.
func (d *Daemon) finishSubAgent(swarmID string, number int, state client.SubAgentEndState, u Usage, reason string, log *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req := client.FinishSubAgentRequest{State: state, CostUsd: u.CostUSD, InputTokens: u.InputTokens, OutputTokens: u.OutputTokens, Reason: optional(reason)}
	resp, err := d.cfg.API.FinishSubAgentWithResponse(ctx, swarmID, number, &client.FinishSubAgentParams{IdempotencyKey: uuid.NewString()}, req)
	if err == nil && resp.JSON200 == nil {
		err = fmt.Errorf("finish_sub_agent: %w", problemError("finish_sub_agent", resp.StatusCode(), resp.ApplicationproblemJSONDefault))
	}
	if err != nil {
		log.Warn("couldn't report how the sub-agent ended", "error", err)
	}
}
