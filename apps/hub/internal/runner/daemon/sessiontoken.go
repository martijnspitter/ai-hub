package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Session tokens (ADR-0034, slice 3). A daemon that runs as a runner never gives a session its own credential: for
// each turn it asks the hub, with the runner token, for a token bound to that session and to the turn's items, writes
// it to a file of its own (0600, named by the session), points the session's HUB_TOKEN_FILE at it, renews it while the
// turn runs, and revokes it and removes the file when the turn ends. The runner token never reaches a session: not in its
// environment, argv, prompt or logs (ADR-0012), and not in a file a session can read. A daemon on a plain agent token
// (no runner) has nothing to mint with and hands its sessions the agent token file as before.

// DefaultTokenRenew is how often a running turn's token is minted again: before its hour is up.
const DefaultTokenRenew = 40 * time.Minute

var errNoTokenDir = errors.New("couldn't make a directory for the sessions' token files")

// usesSessionTokens reports whether this daemon mints a token per session: only a runner can.
func (d *Daemon) usesSessionTokens() bool { return d.cfg.RunnerID != "" }

// tokenFileFor is the file a session's token is written to: its own, in a directory only the daemon's user can enter.
func (d *Daemon) tokenFileFor(sessionID string) (string, error) {
	d.tokenDirOnce.Do(func() {
		if d.cfg.SessionTokenDir != "" {
			if d.tokenDirErr = os.MkdirAll(d.cfg.SessionTokenDir, 0o700); d.tokenDirErr == nil {
				d.tokenDir = d.cfg.SessionTokenDir
			}
			return
		}
		d.tokenDir, d.tokenDirErr = os.MkdirTemp("", "hub-session-tokens-")
		d.ownTokenDir = d.tokenDirErr == nil
	})
	if d.tokenDirErr != nil {
		return "", fmt.Errorf("%w: %w", errNoTokenDir, d.tokenDirErr)
	}
	return filepath.Join(d.tokenDir, sessionID), nil
}

// removeTokenDir removes the temporary directory of token files when the daemon stops.
func (d *Daemon) removeTokenDir() {
	if d.ownTokenDir {
		_ = os.RemoveAll(d.tokenDir)
	}
}

// sessionToken is the token a session runs with: its file, kept fresh while the turn runs.
type sessionToken struct {
	d    *Daemon
	file string
	req  client.CreateSessionTokenRequest
	// scope is the scope the hub gave the token: it decides from its own records, never from the request.
	scope client.SessionTokenResponseScope

	closed sync.Once
	mu     sync.Mutex
	id     string
	cancel context.CancelFunc
	done   chan struct{}
}

// openSessionToken mints the session's token for the turn (the items it runs for, or the swarm of a lead wake; a
// sub-agent's names neither), writes it to the session's own file and keeps it fresh until close. A hub refusal comes
// back as a *mintError.
func (d *Daemon) openSessionToken(ctx context.Context, sessionID string, itemIDs []string, swarmID, label string) (*sessionToken, error) {
	req := client.CreateSessionTokenRequest{SessionId: sessionID, SwarmId: optional(swarmID), Label: optional(label)}
	if len(itemIDs) > 0 {
		req.ItemIds = &itemIDs
	}
	return d.openSessionTokenFor(ctx, req)
}

// openSessionTokenFor is openSessionToken for a turn the request already describes (a command's: its invocation).
func (d *Daemon) openSessionTokenFor(ctx context.Context, req client.CreateSessionTokenRequest) (*sessionToken, error) {
	file, err := d.tokenFileFor(req.SessionId)
	if err != nil {
		return nil, err
	}
	t := &sessionToken{d: d, file: file, req: req}
	if err := t.mint(ctx); err != nil {
		return nil, err
	}
	renewCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	t.cancel, t.done = cancel, make(chan struct{})
	go t.renew(renewCtx)
	return t, nil
}

// mintError is the hub's refusal of a mint: its problem code says why.
type mintError struct {
	Status int
	Code   string
	err    error
}

func (e *mintError) Error() string { return e.err.Error() }
func (e *mintError) Unwrap() error { return e.err }

// Codes of the hub's refusals the daemon acts on.
const (
	codeScopeNarrower  = "session_scope_narrower"
	codeTriggerUnknown = "session_trigger_unknown"
)

func (t *sessionToken) mint(ctx context.Context) error {
	resp, err := t.d.cfg.API.CreateSessionTokenWithResponse(ctx, t.req)
	if err != nil {
		return err
	}
	if resp.JSON201 == nil {
		me := &mintError{Status: resp.StatusCode(), err: problemError("create_session_token", resp.StatusCode(), resp.ApplicationproblemJSONDefault)}
		if p := resp.ApplicationproblemJSONDefault; p != nil {
			me.Code = p.Code
		}
		return me
	}
	// The file is replaced atomically at 0600: a session reading it gets the old token or the new one. The token
	// goes to this file and nowhere else (never argv, a log or the prompt).
	if err := writePrivate(t.file, resp.JSON201.Token+"\n"); err != nil {
		return fmt.Errorf("write the session's token file: %w", err)
	}
	t.mu.Lock()
	t.id, t.scope = resp.JSON201.Id, resp.JSON201.Scope
	t.mu.Unlock()
	return nil
}

// renew mints the token again every TokenRenew while the turn runs, rewriting the file.
func (t *sessionToken) renew(ctx context.Context) {
	defer close(t.done)
	tick := time.NewTicker(t.d.cfg.TokenRenew)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := t.mint(ctx); err != nil && ctx.Err() == nil {
				t.d.log.WarnContext(ctx, "couldn't renew a session's token; the turn goes on with the one it has", "session", t.req.SessionId, "error", err)
			}
		}
	}
}

// close ends the token when its turn ends: it stops the renewal, revokes the token on the hub (own context: a turn
// cancelled by a daemon stop still revokes) and removes the file.
func (t *sessionToken) close() {
	if t == nil {
		return
	}
	t.closed.Do(t.end)
}

func (t *sessionToken) end() {
	t.cancel()
	<-t.done
	t.mu.Lock()
	id := t.id
	t.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := t.d.cfg.API.RevokeSessionTokenWithResponse(ctx, id)
	if err == nil && resp.StatusCode() != client.StatusNoContent {
		err = problemError("revoke_session_token", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if err != nil {
		t.d.log.Warn("couldn't revoke a session's token; it ends with its session", "session", t.req.SessionId, "error", err)
	}
	_ = os.Remove(t.file)
}
