package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// renderOverview prints where a thread stands (#364) compactly, for an agent that wants to catch up without reading it
// all: who is at work, what waits on whom, the pull requests and issues with their state, who took part and what
// happened last. now is when "ago" counts from.
func renderOverview(w io.Writer, o client.ThreadOverview, now time.Time, limit int) error {
	p := &printer{w: w}
	p.f("Thread %s · %s\n", o.ThreadId, o.State)
	renderStatus(p, o.Status, now)
	renderTopics(p, o.Topics)

	if len(o.Agents) == 0 {
		p.f("Agents at work: none\n")
	} else {
		p.f("Agents at work:\n")
		for _, a := range o.Agents {
			extra := ""
			if a.State == client.AgentActivityStateQueued && a.RunnerOffline {
				extra = " (no runner connected)"
			}
			if a.AskId != nil {
				extra += " (" + *a.AskId + ")"
			}
			if a.QueuedCount != nil && *a.QueuedCount > 0 {
				extra += fmt.Sprintf(" (%d queued)", *a.QueuedCount)
			}
			p.f("  @%s %s for %s%s\n", a.Agent.Handle, strings.ReplaceAll(string(a.State), "_", " "), age(now.Sub(a.Since)), extra)
		}
	}

	if len(o.WaitingOn) == 0 {
		p.f("Waiting on: nothing\n")
	} else {
		p.f("Waiting on:\n")
		for _, x := range o.WaitingOn {
			who := "no one yet"
			if len(x.Who) > 0 {
				who = handles(x.Who)
			}
			p.f("  %s %s [%s] %q → %s, %s\n", x.Kind, x.Id, x.State, preview(x.Title, 80), who, age(now.Sub(x.Since)))
		}
	}

	if len(o.References) == 0 {
		p.f("Pull requests and issues: none\n")
	} else {
		p.f("Pull requests and issues:\n")
		for _, r := range o.References {
			state := r.State
			if state == "unknown" {
				state = "state unknown"
			}
			title := ""
			if r.Title != nil && *r.Title != "" {
				title = " " + preview(*r.Title, 80)
			}
			p.f("  %s %s%s\n", r.Label, state, title)
		}
	}

	if len(o.Participants) == 0 {
		p.f("Participants: none\n")
	} else {
		p.f("Participants: %s\n", handles(o.Participants))
	}

	if len(o.Activity.Items) == 0 {
		p.f("Activity: none\n")
	} else {
		p.f("Activity (newest first):\n")
		for _, e := range o.Activity.Items {
			p.f("  %s ago  %s\n", age(now.Sub(e.At)), activityLine(e))
		}
		if o.Activity.More {
			p.f("  … more: hub read %s --overview --limit %d\n", o.ThreadId, min(limit*2, 100))
		}
	}
	return p.err
}

// renderStatus prints the thread's newest status card first (#302): title and state, goal, decisions and open points
// with owner and state. Nothing when the thread has none.
func renderStatus(p *printer, st *client.ThreadStatus, now time.Time) {
	if st == nil {
		return
	}
	c := st.Card
	p.f("Status (%s, updated %s ago): %s · %s\n", st.MessageId, age(now.Sub(st.UpdatedAt)), c.State, c.Title)
	if c.Goal != nil {
		p.f("  Goal: %s\n", *c.Goal)
	}
	if c.Decisions != nil && len(*c.Decisions) > 0 {
		p.f("  Decisions:\n")
		for _, d := range *c.Decisions {
			ref := ""
			if d.MessageId != nil {
				ref = " (" + *d.MessageId + ")"
			}
			p.f("    - %s%s\n", d.Text, ref)
		}
	}
	if c.OpenPoints != nil && len(*c.OpenPoints) > 0 {
		p.f("  Open points:\n")
		for _, pt := range *c.OpenPoints {
			owner := ""
			if pt.Owner != nil {
				owner = " (@" + pt.Owner.Handle + ")"
			}
			p.f("    [%s] %s%s\n", pt.State, pt.Text, owner)
		}
	}
}

// renderTopics prints the thread's topics (#278): a counts line (buckets with none are left out), then one line each:
// bucket, kind and id to jump to, title, and who has it or who it waits on.
func renderTopics(p *printer, t client.ThreadTopics) {
	if t.Counts.Total == 0 {
		p.f("Topics: none\n")
		return
	}
	var parts []string
	for _, b := range []struct {
		n    int
		name string
	}{{t.Counts.Done, "done"}, {t.Counts.InProgress, "in progress"}, {t.Counts.NotStarted, "not started"}, {t.Counts.Stuck, "stuck"}, {t.Counts.Waiting, "waiting"}} {
		if b.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", b.n, b.name))
		}
	}
	p.f("Topics %d: %s\n", t.Counts.Total, strings.Join(parts, " · "))
	for _, it := range t.Items {
		who := ""
		if len(it.Who) > 0 {
			who = " → " + handles(it.Who)
		}
		p.f("  [%s] %s %s %q%s\n", strings.ReplaceAll(string(it.Bucket), "_", " "), strings.ReplaceAll(string(it.Kind), "_", " "), it.Id, preview(it.Title, 80), who)
	}
}

func activityLine(e client.ThreadActivityEntry) string {
	by := ""
	if e.Actor != nil {
		by = " by @" + e.Actor.Handle
	}
	state := ""
	if e.State != nil {
		state = *e.State
	}
	title := preview(e.Title, 60)
	switch string(e.Type) {
	case "ask_asked":
		return "ask asked" + by + ": " + title
	case "ask_answered":
		return "ask answered" + by + ": " + title
	case "handoff_requested":
		return "handoff requested" + by + ": " + title
	case "handoff_updated":
		return "handoff " + state + by + ": " + title
	case "task_created":
		return "task created" + by + ": " + title
	case "task_updated":
		return "task " + state + by + ": " + title
	case "reference_linked":
		return "linked " + e.Title + by
	case "agent_state":
		return "agent " + state + by
	case "thread_closed":
		return "thread " + e.Title
	}
	return fmt.Sprintf("%s%s: %s", e.Type, by, title) // a type this CLI doesn't know yet
}

// printer writes lines and keeps the first error.
type printer struct {
	w   io.Writer
	err error
}

func (p *printer) f(format string, a ...any) {
	if p.err == nil {
		_, p.err = fmt.Fprintf(p.w, format, a...)
	}
}
