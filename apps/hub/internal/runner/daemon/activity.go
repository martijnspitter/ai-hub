package daemon

import (
	"regexp"
	"sort"
	"strings"
)

// What the daemon is doing now, for its terminal (#707): `hub daemon run` shows it with the Program Status Protocol.

// Activity is what the daemon is doing: how many turns run, and why a turn waits. Never text from a thread or a
// transcript (ADR-0006, ADR-0013): a count and the reason the session's note already shows.
type Activity struct {
	Turns   int    // turns running now, the waiting ones included
	Waiting int    // how many of them wait on a usage limit or the connection
	Reason  string // why one waits, "usage limit until 14:30"; "" when none does
}

// Activity is what the daemon is doing now.
func (d *Daemon) Activity() Activity {
	d.mu.Lock()
	defer d.mu.Unlock()
	a := Activity{Turns: d.turns, Waiting: len(d.paused)}
	notes := make([]string, 0, len(d.paused))
	for _, n := range d.paused {
		notes = append(notes, n)
	}
	sort.Strings(notes)
	if len(notes) > 0 {
		a.Reason = PausedReason(notes[0])
	}
	return a
}

// activityChanged tells OnActivity what the daemon does now.
func (d *Daemon) activityChanged() {
	if d.cfg.OnActivity != nil {
		d.cfg.OnActivity(d.Activity())
	}
}

var noteUntil = regexp.MustCompile(`^paused: (usage limit until \d{2}:\d{2})\b`)

// PausedReason is the short reason a session's note gives for waiting ("usage limit until 14:30", "usage limit",
// "connection lost"), or "" for any other note: notes can hold more (the commands the harness was denied), and that
// stays out of a terminal's tab.
func PausedReason(note string) string {
	switch {
	case noteUntil.MatchString(note):
		return noteUntil.FindStringSubmatch(note)[1]
	case strings.HasPrefix(note, "paused: usage limit"):
		return "usage limit"
	case note == connNote:
		return "connection lost"
	}
	return ""
}
