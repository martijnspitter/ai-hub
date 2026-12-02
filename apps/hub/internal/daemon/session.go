package daemon

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/client"
)

// claimed is the thread's session this process holds for a turn.
type claimed struct {
	session client.ThreadSession
	resume  bool // an existing session: resume it; else start it
}

// errBusy means another process holds the thread's session.
var errBusy = errors.New("the thread's session is held elsewhere")

// claim takes the thread's session for a turn: it resumes the open session when it runs on this harness, has been
// idle less than FreshFor and no other runner started it (its harness session is on that machine), and otherwise
// starts a new one (which ends the old one). Either way this process holds it until it releases it.
func (d *Daemon) claim(ctx context.Context, threadID string) (claimed, error) {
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
		if s.Harness == d.cfg.Recipe.Harness && time.Since(s.UpdatedAt) < d.cfg.FreshFor && !otherRunner {
			held, err := d.hold(ctx, s.Id, client.HoldThreadSessionStateWorking)
			if err == nil {
				return claimed{session: held, resume: true}, nil
			}
			if !errors.Is(err, errEnded) {
				return claimed{}, err
			}
		}
	}
	return d.start(ctx, threadID)
}

func (d *Daemon) start(ctx context.Context, threadID string) (claimed, error) {
	hold := int(d.cfg.Hold.Seconds())
	resp, err := d.cfg.API.StartThreadSessionWithResponse(ctx, &client.StartThreadSessionParams{IdempotencyKey: uuid.NewString()},
		client.StartThreadSessionRequest{
			ThreadId: threadID, Harness: d.cfg.Recipe.Harness, ResumeId: uuid.NewString(), Mode: client.WakeModeTalk,
			Holder: d.cfg.Holder, HoldSeconds: &hold, Repo: optional(d.cfg.Repo),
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
	return claimed{session: held}, err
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
	hold := int(d.cfg.Hold.Seconds())
	resp, err := d.cfg.API.HoldThreadSessionWithResponse(ctx, id, &client.HoldThreadSessionParams{IdempotencyKey: uuid.NewString()},
		client.HoldThreadSessionRequest{Holder: d.cfg.Holder, State: state, HoldSeconds: &hold})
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	holder := d.cfg.Holder
	resp, err := d.cfg.API.ReleaseThreadSessionWithResponse(ctx, id, &client.ReleaseThreadSessionParams{IdempotencyKey: uuid.NewString()},
		client.ReleaseThreadSessionRequest{Holder: &holder, State: state})
	if err == nil && resp.JSON200 == nil {
		err = problemError("release_thread_session", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if err != nil {
		d.log.Warn("couldn't release the session; its hold expires on its own", "session", id, "error", err)
	}
}

// runTurn claims the thread's session, runs the harness on it, keeps the hold alive while it runs, and releases
// it: idle after a turn, ended when a new session's first turn failed (the harness may never have created it).
func (d *Daemon) runTurn(ctx context.Context, threadID string, latest client.InboxItem) (outcome, error) {
	c, err := d.claim(ctx, threadID)
	if errors.Is(err, errBusy) {
		return turnBusy, err
	}
	if err != nil {
		return turnFailed, err
	}
	s := c.session
	log := d.log.With("thread", threadID, "session", s.Id, "resume_id", s.ResumeId, "resume", c.resume)
	log.InfoContext(ctx, "turn starting")

	renewed, stopRenewing := context.WithCancel(ctx)
	defer stopRenewing()
	go func() {
		tick := time.NewTicker(d.cfg.Hold / 3)
		defer tick.Stop()
		for {
			select {
			case <-renewed.Done():
				return
			case <-tick.C:
				if _, err := d.hold(renewed, s.Id, client.HoldThreadSessionStateWorking); err != nil && renewed.Err() == nil {
					log.WarnContext(renewed, "couldn't renew the session's hold", "error", err)
				}
			}
		}
	}()

	err = d.exec(ctx, c.resume, s.ResumeId, threadID, latest.ChannelId, latest.MessageId)
	stopRenewing()
	switch {
	case err == nil:
		d.release(s.Id, client.ReleaseThreadSessionStateIdle)
		return turnDone, nil
	case c.resume:
		d.release(s.Id, client.ReleaseThreadSessionStateIdle)
	default:
		d.release(s.Id, client.ReleaseThreadSessionStateEnded)
	}
	return turnFailed, err
}

// hubEnv are the variables a woken session gets from the daemon instead of the daemon's environment.
// HUB_BRIDGE is left out too: a woken session must not turn on the pi bridge's inbox poller.
var hubEnv = []string{"HUB_TOKEN", "HUB_TOKEN_FILE", "HUB_AS", "HUB_SERVER", "HUB_HARNESS", "HUB_SESSION_LABEL", "HUB_TRIGGER", "HUB_BRIDGE", "HUB_REPO"}

// exec runs one turn of the harness. The session acts as the agent through the token file (never the token in
// argv or the prompt), and its replies say which harness and thread session answered. HUB_TRIGGER is the message
// that woke it: hub sends it with every write, so the loop guard counts from it (#95).
func (d *Daemon) exec(ctx context.Context, resume bool, sessionID, threadID, spaceID, trigger string) error {
	r := d.cfg.Recipe
	cmd := exec.CommandContext(ctx, r.Bin, r.Args(resume, sessionID, r.Prompt(threadID, spaceID))...)
	cmd.Dir = d.cfg.Workdir
	cmd.Env = slices.DeleteFunc(slices.Clone(d.cfg.Env), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains(hubEnv, name)
	})
	cmd.Env = append(cmd.Env, "HUB_SERVER="+d.cfg.Server, "HUB_TOKEN_FILE="+d.cfg.TokenFile, "HUB_HARNESS="+r.Harness,
		"HUB_SESSION_LABEL=thread "+threadID, "HUB_TRIGGER="+trigger)
	if d.cfg.Repo != "" {
		cmd.Env = append(cmd.Env, "HUB_REPO="+d.cfg.Repo)
	}
	// Stopping a turn: SIGTERM, then kill if it hasn't exited after a while.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 10 * time.Second
	var out tail
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w; output ends with: %s", r.Bin, err, out.String())
	}
	return nil
}

// tail keeps the last bytes written to it: a failed turn's output, for the log.
type tail struct{ buf bytes.Buffer }

const tailSize = 2048

func (t *tail) Write(p []byte) (int, error) {
	t.buf.Write(p)
	if extra := t.buf.Len() - tailSize; extra > 0 {
		t.buf.Next(extra)
	}
	return len(p), nil
}

func (t *tail) String() string { return strings.TrimSpace(t.buf.String()) }
