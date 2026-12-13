package cli

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/termstatus"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Program status (#707): hub session tail --follow and hub daemon run tell the terminal what they are doing with the
// Program Status Protocol (internal/clients/termstatus). Only a state and a short reason the hub already shows go out,
// never message text or a transcript (ADR-0006, ADR-0013). Off unless stdout is a terminal, and with HUB_NO_PROGRAM_STATUS=1.

const statusPoll = 3 * time.Second

// sessionReport is the report for a session as the hub holds it: its state, and why it waits or failed.
func sessionReport(s client.ThreadSession) termstatus.Report {
	failed := s.EndReason != nil && *s.EndReason == client.ThreadSessionEndReasonTurnFailed
	switch s.State {
	case client.ThreadSessionStateStarting, client.ThreadSessionStateWorking:
		return termstatus.Report{State: termstatus.Working, Msg: "turn running"}
	case client.ThreadSessionStateWaiting:
		note := ""
		if s.Note != nil {
			note = *s.Note
		}
		switch reason := daemon.PausedReason(note); {
		case reason != "":
			return termstatus.Report{State: termstatus.Blocked, Msg: reason}
		case note == "":
			return termstatus.Report{State: termstatus.Blocked, Kind: termstatus.Question, Msg: "waiting for an answer"}
		}
		return termstatus.Report{State: termstatus.Blocked, Msg: "waiting"} // a note can hold more than a tab should show
	case client.ThreadSessionStateIdle, client.ThreadSessionStateEnded:
		if failed {
			return termstatus.Report{State: termstatus.Error, Msg: "turn failed"}
		}
		if s.State == client.ThreadSessionStateEnded {
			return termstatus.Report{State: termstatus.Done, Msg: "session ended"}
		}
		return termstatus.Report{State: termstatus.Done, Msg: "turn finished"}
	}
	return termstatus.Report{State: termstatus.Idle}
}

// followStatus keeps the terminal's status for the session that hub session tail --follow reads: the hub's state for it
// (polled), and a new turn at once when the transcript shows a prompt. It returns what the transcript callback calls
// at each prompt, and a stop that ends the polling and leaves the record right: a finished or failed turn stays for
// the person to find, a running or waiting one is cleared (the terminal drops those on exit anyway).
func followStatus(ctx context.Context, tw *termstatus.Writer, s *session, first client.ThreadSession) (turnStarted func(turn int), stop func()) {
	if tw == nil {
		return func(int) {}, func() {}
	}
	var mu sync.Mutex
	last := first.State
	lastNote := first.Note
	var final termstatus.State
	report := func(r termstatus.Report) {
		mu.Lock()
		defer mu.Unlock()
		final = r.State
		tw.Report(r)
	}
	report(sessionReport(first))
	pollCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(statusPoll)
		defer t.Stop()
		for {
			select {
			case <-pollCtx.Done():
				return
			case <-t.C:
			}
			cur, err := findThreadSession(pollCtx, s, first.Id)
			if err != nil {
				continue // a hub that doesn't answer for a moment: keep what the tab shows
			}
			if cur.State != last || !equalNote(cur.Note, lastNote) {
				last, lastNote = cur.State, cur.Note
				report(sessionReport(cur))
			}
		}
	}()
	return func(turn int) {
			report(termstatus.Report{State: termstatus.Working, Msg: fmt.Sprintf("turn %d", turn)})
		}, func() {
			cancel()
			<-done
			mu.Lock()
			defer mu.Unlock()
			if final != termstatus.Done && final != termstatus.Error {
				tw.Clear()
			}
		}
}

func equalNote(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// daemonReport is the report for what the daemon does: working with how many turns, blocked while one waits, else idle.
func daemonReport(a daemon.Activity) termstatus.Report {
	switch {
	case a.Waiting > 0:
		msg := a.Reason
		if msg == "" {
			msg = "waiting"
		}
		return termstatus.Report{State: termstatus.Blocked, Msg: msg}
	case a.Turns == 1:
		return termstatus.Report{State: termstatus.Working, Msg: "1 turn"}
	case a.Turns > 1:
		return termstatus.Report{State: termstatus.Working, Msg: fmt.Sprintf("%d turns", a.Turns)}
	}
	return termstatus.Report{State: termstatus.Idle}
}

// daemonTerminalStatus returns the daemon's OnActivity hook, which reports through tw (nil: none), and the call that
// starts it with the daemon. It rereads the daemon's activity under a lock, so reports from several goroutines
// can't arrive out of order.
func daemonTerminalStatus(tw *termstatus.Writer) (hook func(daemon.Activity), attach func(*daemon.Daemon), stop func()) {
	if tw == nil {
		return nil, func(*daemon.Daemon) {}, func() {}
	}
	var mu sync.Mutex
	var d *daemon.Daemon
	return func(daemon.Activity) {
			mu.Lock()
			defer mu.Unlock()
			if d != nil {
				tw.Report(daemonReport(d.Activity()))
			}
		}, func(x *daemon.Daemon) {
			mu.Lock()
			defer mu.Unlock()
			d = x
			tw.Report(daemonReport(d.Activity()))
		}, func() {
			mu.Lock()
			defer mu.Unlock()
			d = nil
			tw.Clear()
		}
}
