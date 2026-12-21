package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// Command invocations (ADR-0038, #430 slice 2). `hub command run` records an invocation for the invoker's own agent; the
// daemon on that agent's runner takes it (`start_command_invocation`: one process wins), gets the prompt, fills in the arguments,
// and runs one turn in the invocation's thread, in talk mode, with the token the hub binds to that invocation (an owner-trigger
// token when the owner asked for it). A linked command's prompt is read from the extension's folder on this machine and never
// goes to the hub (ADR-0012): the hub holds its catalog, the arguments and how the run ended, nothing else. A hub command's prompt
// (amendment 1, #737) comes from the hub, in the start response, in the version the invocation recorded. A command run isn't an
// inbox item, so it goes through the thread's queue like a lead wake does: never next to another turn of that thread.

const commandPrefix = "command:"

// commandInvocationID is the invocation a queued item runs. Hub inbox items never have this prefix.
func commandInvocationID(itemID string) (string, bool) {
	return strings.CutPrefix(itemID, commandPrefix)
}

// commandRun is a taken invocation, ready to run: the prompt is rendered here, from this machine's own file or the hub's text.
type commandRun struct {
	inv       client.CommandInvocation
	prompt    string // the rendered instructions; never sent anywhere
	context   string // HUB_COMMAND_CONTEXT_JSON
	channelID string
}

func (r *commandRun) ref() string { return r.inv.ExtensionId + "/" + r.inv.CommandId }

// refusal is a run the daemon won't make, with the reason the thread and the hub's record carry: a short sentence of the daemon's
// own (never a path, a prompt's text or the turn's output).
type refusal struct{ reason string }

func (e *refusal) Error() string { return e.reason }

// stoppedReason is how a run ends that its daemon stopped in the middle of (#848).
const stoppedReason = "the daemon stopped during the run; run it again"

// watchCommands ends the runs a daemon before this one left behind, and takes the agent's queued command invocations until ctx ends.
func (d *Daemon) watchCommands(ctx context.Context) {
	sweep := true
	for ctx.Err() == nil {
		if sweep {
			sweep = d.endStoppedCommands(ctx)
		}
		d.pollCommands(ctx)
		sleep(ctx, d.cfg.CommandPoll)
	}
}

func (d *Daemon) pollCommands(ctx context.Context) {
	limit := 20
	resp, err := d.cfg.API.ListCommandInvocationsWithResponse(ctx, &client.ListCommandInvocationsParams{Limit: &limit})
	if err != nil || resp.JSON200 == nil {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't list the agent's command invocations; retrying", "error", err)
		}
		return
	}
	for _, inv := range resp.JSON200.Data {
		if inv.State == client.CommandInvocationStateQueued {
			d.takeCommand(ctx, inv)
		}
	}
}

// endStoppedCommands ends, as failed, the agent's invocations still `running` on this runner that this process isn't running: the
// daemon that took them stopped in the middle (a crash, a sleeping laptop, a kill; a stop says so itself, see endCommand) and no turn
// continues them, so they would stay running for good (#848). The hub lets a runner end only the runs it took itself, so another
// machine's runs are never touched. A run whose thread's session is held by another process is left: that process may still be
// working on it. The result says whether to look again (the hub didn't answer, or a turn was alive).
func (d *Daemon) endStoppedCommands(ctx context.Context) (again bool) {
	limit, state := 100, client.CommandInvocationStateRunning
	resp, err := d.cfg.API.ListCommandInvocationsWithResponse(ctx, &client.ListCommandInvocationsParams{State: &state, Limit: &limit})
	if err != nil || resp.JSON200 == nil {
		if ctx.Err() == nil {
			d.log.WarnContext(ctx, "couldn't list the agent's running command invocations; retrying", "error", err)
		}
		return true
	}
	for _, inv := range resp.JSON200.Data {
		if !d.ownedByThisRunner(inv) || d.isLiveCommand(inv.Id) || inv.ThreadId == nil || *inv.ThreadId == "" {
			continue
		}
		if d.turnIsAlive(ctx, *inv.ThreadId) {
			again = true
			continue
		}
		log := d.log.With("invocation", inv.Id, "command", inv.ExtensionId+"/"+inv.CommandId)
		log.InfoContext(ctx, "ending a command run the previous daemon left running")
		d.endCommand(inv, client.CommandFinishStateFailed, stoppedReason, log)
		d.tellCommandFailed(ctx, inv, stoppedReason)
	}
	return again
}

// ownedByThisRunner says whether this daemon's runner took the invocation (a daemon with no runner: one taken with no runner).
func (d *Daemon) ownedByThisRunner(inv client.CommandInvocation) bool {
	if inv.RunnerId == nil {
		return d.cfg.RunnerID == ""
	}
	return *inv.RunnerId == d.cfg.RunnerID
}

func (d *Daemon) isLiveCommand(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.liveCommands[id]
}

// turnIsAlive says whether another process holds a session in the thread right now (its hold is renewed while its turn runs). When
// the hub can't say, it counts as alive: the daemon looks again.
func (d *Daemon) turnIsAlive(ctx context.Context, threadID string) bool {
	resp, err := d.cfg.API.ListThreadSessionsWithResponse(ctx, &client.ListThreadSessionsParams{ThreadId: &threadID})
	if err != nil || resp.JSON200 == nil {
		return true
	}
	for _, s := range resp.JSON200.Data {
		if s.Holder != nil && *s.Holder != d.cfg.Holder && s.HeldUntil != nil && s.HeldUntil.After(d.now()) {
			return true
		}
	}
	return false
}

// takeCommand takes the invocation (one process wins), prepares it from the local folder and queues its turn in its thread.
// What can't run here ends failed, with the reason, and the thread says so.
func (d *Daemon) takeCommand(ctx context.Context, inv client.CommandInvocation) {
	log := d.log.With("invocation", inv.Id, "command", inv.ExtensionId+"/"+inv.CommandId)
	taken, err := d.cfg.API.StartCommandInvocationWithResponse(ctx, inv.Id, &client.StartCommandInvocationParams{IdempotencyKey: uuid.NewString()})
	if err != nil || taken.JSON200 == nil {
		if err != nil && ctx.Err() == nil {
			log.WarnContext(ctx, "couldn't take a command invocation", "error", err)
		}
		return // another process took it, or it is gone
	}
	d.mu.Lock()
	if d.liveCommands == nil {
		d.liveCommands = map[string]bool{}
	}
	d.liveCommands[inv.Id] = true
	d.mu.Unlock()
	if ended := taken.JSON200; ended.State == client.CommandInvocationStateFailed {
		d.mu.Lock()
		delete(d.liveCommands, inv.Id)
		d.mu.Unlock()
		// The hub ended it as it was taken (a hub command whose version it no longer holds): the thread hears why.
		reason := "the hub ended it"
		if ended.Reason != nil {
			reason = *ended.Reason
		}
		log.InfoContext(ctx, "the hub ended the command as it was taken", "reason", reason)
		d.tellCommandFailed(ctx, inv, reason)
		return
	}
	run, err := d.prepareCommand(ctx, *taken.JSON200)
	if err != nil {
		var no *refusal
		if !errors.As(err, &no) {
			no = &refusal{reason: "the daemon couldn't prepare the command"}
			log.WarnContext(ctx, "couldn't prepare a command", "error", err)
		}
		d.endCommand(inv, client.CommandFinishStateFailed, no.reason, log)
		d.tellCommandFailed(ctx, inv, no.reason)
		return
	}
	d.mu.Lock()
	if d.commands == nil {
		d.commands = map[string]*commandRun{}
	}
	d.commands[inv.Id] = run
	d.mu.Unlock()
	log.InfoContext(ctx, "command invocation taken", "thread", *inv.ThreadId)
	d.enqueue(ctx, client.InboxItem{Id: commandPrefix + inv.Id, ThreadId: *inv.ThreadId, ChannelId: run.channelID})
}

// prepareCommand renders the prompt: a hub command's from the hub's start response, a linked one's from the extension's folder on
// this machine. Every refusal says why in one sentence.
func (d *Daemon) prepareCommand(ctx context.Context, inv client.CommandInvocation) (*commandRun, error) {
	switch {
	case inv.ThreadId == nil || *inv.ThreadId == "": // the hub records none now (#769); one recorded before still waits for a refusal
		return nil, &refusal{"this version runs a command only in a thread: run it from one (hub command run --thread msg_…)"}
	case inv.Kind != string(extmanifest.KindPrompt):
		return nil, &refusal{"only prompt commands run in this version"}
	case inv.Effects == extmanifest.EffectsWrite && inv.Invoker.Type != client.ActorTypeUser:
		// The hub refuses a write command in a turn someone else started; here it also stays the owner's own ask.
		return nil, &refusal{"a command that writes runs only when its owner asked for it, not when an agent did"}
	}
	text, err := d.commandPrompt(inv)
	if err != nil {
		return nil, err
	}
	thread := *inv.ThreadId
	channel := ""
	if resp, err := d.cfg.API.GetThreadWithResponse(ctx, thread, &client.GetThreadParams{}); err == nil && resp.JSON200 != nil {
		channel = resp.JSON200.Thread.ChannelId
	}
	run := &commandRun{inv: inv, channelID: channel}
	vars := map[string]string{"thread": thread, "invoker": oneLine(inv.Invoker.DisplayName), "command": run.ref()}
	for id, v := range inv.Args {
		vars["arg."+id] = oneLine(v)
	}
	var refs map[string]client.CommandReference
	if inv.References != nil {
		refs = *inv.References
	}
	for id, ref := range refs {
		vars["arg."+id] = ReferenceLine(ref) // a reference argument: the item as the hub resolved it (#732)
	}
	run.prompt = extmanifest.RenderPrompt(text, vars)
	raw, err := json.Marshal(CommandContext{
		Command: run.ref(), Invocation: inv.Id, Thread: thread, Message: thread,
		Invoker: CommandActor{ID: inv.Invoker.Id, Type: string(inv.Invoker.Type), Handle: inv.Invoker.Handle, Name: inv.Invoker.DisplayName}, Arguments: inv.Args,
		References: refs, Output: inv.Output,
	})
	if err != nil {
		return nil, err
	}
	run.context = string(raw)
	return run, nil
}

// commandPrompt is the text of the invocation's prompt: the hub's for a hub command (the start response carries it), else the
// linked extension's file on this machine.
func (d *Daemon) commandPrompt(inv client.CommandInvocation) (string, error) {
	if inv.Source == client.CommandSourceHub {
		if inv.Prompt == nil || *inv.Prompt == "" {
			return "", &refusal{"the hub sent no prompt for this command"}
		}
		return *inv.Prompt, nil
	}
	dir, ok := "", false
	if d.cfg.ExtensionDir != nil {
		dir, ok = d.cfg.ExtensionDir(inv.ExtensionId)
	}
	if !ok {
		return "", &refusal{fmt.Sprintf("the extension %s isn't linked on this machine (hub extension link <folder>)", inv.ExtensionId)}
	}
	text, err := extmanifest.ReadPrompt(os.DirFS(dir), inv.CommandId)
	if err != nil {
		return "", &refusal{err.Error()}
	}
	return text, nil
}

// CommandContext is HUB_COMMAND_CONTEXT_JSON (ADR-0038 decision 4): what the run is about. `hub command context` prints it and
// `hub command result` takes the invocation from it. There is no selection yet, and the only message a run is bound to is its thread's root.
type CommandContext struct {
	Command    string            `json:"command"`
	Invocation string            `json:"invocation"`
	Thread     string            `json:"thread"`
	Message    string            `json:"message"`
	Invoker    CommandActor      `json:"invoker"`
	Arguments  map[string]string `json:"arguments"`
	// References: the pull request or issue each reference argument names, by argument id, as the hub resolved it (#732).
	References map[string]client.CommandReference `json:"references,omitempty"`
	// Output: what the answer must hold ([commands.output], ADR-0038 amendment 2), to post with hub command result <invocation>.
	Output *client.CommandOutput `json:"output,omitempty"`
}

// ReferenceLine is a reference argument's item as its prompt gets it, on one line: `acme/web-app#812 Fix login (open, CI passed)`.
func ReferenceLine(r client.CommandReference) string {
	title := ""
	if r.Title != nil {
		title = *r.Title
	}
	var ci *references.CI
	if r.Ci != nil {
		ci = &references.CI{State: r.Ci.State, Done: r.Ci.Done, Total: r.Ci.Total, Failed: r.Ci.Failed}
	}
	return references.Line(r.Label, title, r.State, ci)
}

// CommandActor is who ran a command.
type CommandActor struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Handle string `json:"handle"`
	Name   string `json:"name"`
}

// oneLine keeps a value on one line, so an argument can't start lines of its own in a prompt.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// endCommand reports how a run ended, on its own context: a run that ended because the daemon itself stops still reports.
func (d *Daemon) endCommand(inv client.CommandInvocation, state client.FinishCommandInvocationRequestState, reason string, log *slog.Logger) {
	d.mu.Lock()
	delete(d.liveCommands, inv.Id)
	d.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req := client.FinishCommandInvocationRequest{State: state, Reason: optional(reason)}
	err := d.finishCommand(ctx, inv.Id, req)
	if err != nil && state == client.CommandFinishStateFailed && reason != failedPlain && strings.Contains(err.Error(), "secret_detected") {
		// The hub's secret guard refused the harness's words (ADR-0012): the invocation still ends, with a reason of the daemon's own.
		req.Reason = optional(failedPlain)
		err = d.finishCommand(ctx, inv.Id, req)
	}
	if err != nil {
		log.Warn("couldn't report how the command ended", "error", err)
	}
}

// failedPlain is the reason of a failed turn when the hub refuses to carry what the harness said.
const failedPlain = "the turn failed"

func (d *Daemon) finishCommand(ctx context.Context, id string, req client.FinishCommandInvocationRequest) error {
	resp, err := d.cfg.API.FinishCommandInvocationWithResponse(ctx, id, &client.FinishCommandInvocationParams{IdempotencyKey: uuid.NewString()}, req)
	if err == nil && resp.JSON200 == nil {
		err = problemError("finish_command_invocation", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	return err
}

// tellCommandFailed says in the thread why a command didn't run, as the agent (once per invocation).
func (d *Daemon) tellCommandFailed(ctx context.Context, inv client.CommandInvocation, reason string) {
	if inv.ThreadId == nil || *inv.ThreadId == "" {
		return
	}
	key, ref := "command-failed-"+inv.Id, "`/"+inv.ExtensionId+"/"+inv.CommandId+"`"
	err := d.sayInThreadErr(ctx, *inv.ThreadId, key, fmt.Sprintf("I couldn't run %s: %s.", ref, strings.TrimSuffix(reason, ".")))
	if err != nil && ctx.Err() == nil {
		// The hub's secret guard may refuse what the harness said (ADR-0012, #710): say that it failed, and where the details are.
		err = d.sayInThreadErr(ctx, *inv.ThreadId, key+"-plain",
			"I couldn't run "+ref+": the turn failed. The details are in the daemon's log (hub daemon logs).")
	}
	if err != nil && ctx.Err() == nil {
		d.log.WarnContext(ctx, "couldn't tell the thread why the command failed", "thread", *inv.ThreadId, "error", err)
	}
}

// commandTurn runs the command queued in the thread (one per turn), then reports how it ended. A thread session held elsewhere is
// waited for a few times; a turn the hub's rules refuse or that failed ends the invocation failed, with the reason.
func (d *Daemon) commandTurn(ctx context.Context, threadID string, items []client.InboxItem) {
	id, _ := commandInvocationID(items[0].Id)
	d.mu.Lock()
	run := d.commands[id]
	delete(d.commands, id)
	d.mu.Unlock()
	d.settle(items[0].Id)
	if run == nil {
		return
	}
	log := d.log.With("thread", threadID, "invocation", id, "command", run.ref())
	state, reason := d.runCommand(ctx, threadID, run, log)
	if state == client.CommandFinishStateFailed {
		d.tellCommandFailed(context.WithoutCancel(ctx), run.inv, reason)
	}
	d.endCommand(run.inv, state, reason, log)
}

func (d *Daemon) runCommand(ctx context.Context, threadID string, run *commandRun, log *slog.Logger) (client.FinishCommandInvocationRequestState, string) {
	d.countTurn(1)
	defer d.countTurn(-1)
	busy := 0
	for {
		res, err := d.runCommandTurn(ctx, threadID, run)
		for res == turnFailed && d.lostConnection(ctx, err) {
			log.WarnContext(ctx, "the command's turn failed because the hub is unreachable; waiting for it", "error", err)
			if d.connWait(ctx, d.turnClass(threadID, false), nil) != nil {
				break
			}
			res, err = d.runCommandTurn(ctx, threadID, run)
		}
		var no *refusal
		switch {
		case ctx.Err() != nil:
			return client.CommandFinishStateFailed, "the daemon stopped before the command finished"
		case res == turnDone:
			log.InfoContext(ctx, "command done")
			return client.CommandFinishStateDone, ""
		case res == turnStopped:
			return client.CommandFinishStateFailed, "the owner stopped the session"
		case errors.As(err, &no):
			log.InfoContext(ctx, "not running the command", "reason", no.reason)
			return client.CommandFinishStateFailed, no.reason
		case res == turnBusy && busy < d.cfg.MaxAttempts:
			busy++
			log.InfoContext(ctx, "another process holds the thread's session; trying again", "attempt", busy)
			sleep(ctx, d.cfg.LeadWakeBackoff<<(busy-1))
			continue
		case res == turnBusy:
			return client.CommandFinishStateFailed, "the thread's session is held by another process"
		}
		log.WarnContext(ctx, "the command's turn failed", d.turnFailureAttrs(err)...)
		return client.CommandFinishStateFailed, commandFailure(err)
	}
}

// runCommandTurn claims the thread's session in talk mode, runs the harness on the rendered prompt with the invocation's token and
// releases the session, as a turn for an inbox item does (runTurn). Talk mode only: a command never gets work mode here, whatever
// its effects; the harness's talk-mode tools and the token's scope are what it may do.
func (d *Daemon) runCommandTurn(ctx context.Context, threadID string, run *commandRun) (res outcome, err error) {
	var held *claimed
	defer func() {
		if p := recover(); p != nil {
			d.logPanic(ctx, "command turn", p)
			if held != nil {
				d.finishFailed(*held, turnFailedReason())
			}
			res, err = turnFailed, fmt.Errorf("the turn panicked: %v", p)
		}
	}()
	c, err := d.claim(ctx, threadID, run.channelID, client.WakeModeTalk)
	if errors.Is(err, errBusy) {
		return turnBusy, err
	}
	var failed *cloneError
	var none *noCheckoutError
	switch {
	case errors.As(err, &failed):
		return turnFailed, &refusal{"this machine can't reach " + client.ShortRepo(failed.repo)}
	case errors.As(err, &none):
		return turnFailed, &refusal{"this runner has no checkout of " + none.repo}
	case err != nil:
		return turnFailed, err
	}
	held = &c
	d.fetchManaged(ctx, c.home)
	tokenFile := d.cfg.TokenFile
	if d.usesSessionTokens() {
		tok, err := d.openCommandToken(ctx, &held, threadID, run)
		if err != nil {
			return turnFailed, err
		}
		c = *held
		defer tok.close()
		tokenFile = tok.file
		if run.inv.Effects == extmanifest.EffectsWrite && tok.scope != client.SessionTokenScopeAgent {
			d.release(c.session.Id, client.ReleaseThreadSessionStateIdle)
			return turnFailed, &refusal{"a command that writes runs only in a turn its owner started"}
		}
	}
	s := c.session
	log := d.log.With("thread", threadID, "session", s.Id, "invocation", run.inv.Id, "mode", client.WakeModeTalk)
	log.InfoContext(ctx, "command turn starting")
	turnCtx, cancelTurn := context.WithCancel(ctx)
	defer cancelTurn()
	var stopped atomic.Bool
	stopRenewing := d.renewHold(ctx, s.Id, threadID, log, func() { stopped.Store(true); cancelTurn() })
	defer stopRenewing()
	var usage Usage
	if d.cfg.BeforeHarness != nil {
		d.cfg.BeforeHarness(threadID)
	}
	_, err = d.execGated(turnCtx, s.Id, "", d.turnClass(threadID, false), execTurn{
		resume: c.resume, sessionID: s.ResumeId, threadID: threadID, spaceID: run.channelID, trigger: threadID,
		mode: client.WakeModeTalk, dir: c.home.Dir, repo: c.repo, missing: c.home.missing, model: d.model(ctx, false), tokenFile: tokenFile, usage: &usage,
		prompt: d.cfg.Recipe.CommandPrompt(CommandFrame{
			Thread: threadID, Command: run.ref(), Invocation: run.inv.Id, Invoker: run.inv.Invoker.DisplayName,
			FromHub: run.inv.Source == client.CommandSourceHub, HasOutput: run.inv.Output != nil, Instructions: run.prompt,
		}),
		commandContext: run.context,
	}, log)
	d.reportUsage(s.Id, "", usage, log)
	stopRenewing()
	switch {
	case stopped.Load() && ctx.Err() == nil:
		d.release(s.Id, client.ReleaseThreadSessionStateEnded)
		return turnStopped, nil
	case ctx.Err() != nil && errors.As(err, new(*pausedError)):
		return turnFailed, err // the session stays waiting, with its note, for the next daemon
	case err == nil:
		d.release(s.Id, client.ReleaseThreadSessionStateIdle)
		return turnDone, nil
	}
	d.finishFailed(c, turnFailedReason())
	return turnFailed, err
}

// openCommandToken mints the token of the command's turn from the hub's record of the invocation. A session whose token is narrower
// than this turn warrants is ended and a new one takes the turn, as for any turn (ADR-0034). The hub's refusal of the invocation
// is the run's refusal.
func (d *Daemon) openCommandToken(ctx context.Context, held **claimed, threadID string, run *commandRun) (*sessionToken, error) {
	for attempt := 0; ; attempt++ {
		c := **held
		req := client.CreateSessionTokenRequest{SessionId: c.session.Id, CommandInvocationId: &run.inv.Id, Label: optional("thread " + threadID)}
		tok, err := d.openSessionTokenFor(ctx, req)
		var refused *mintError
		switch {
		case err == nil:
			return tok, nil
		case !errors.As(err, &refused):
			d.finishFailed(c, nil)
			return nil, err
		case refused.Code == codeScopeNarrower && attempt == 0:
			d.log.InfoContext(ctx, "the command is wider than the session's token; starting a new session", "session", c.session.Id)
			d.release(c.session.Id, client.ReleaseThreadSessionStateEnded)
			next, err := d.start(ctx, threadID, client.WakeModeTalk, c.home, c.repo)
			if err != nil {
				*held = nil
				return nil, err
			}
			*held = &next
		case refused.Code == codeTriggerUnknown:
			d.release(c.session.Id, client.ReleaseThreadSessionStateIdle)
			return nil, &refusal{"the hub doesn't allow this run: the invocation isn't running for this agent in this thread"}
		default:
			d.finishFailed(c, nil)
			return nil, err
		}
	}
}
