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
	renderFields(p, o.ThreadId, o.Overview, now)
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
			if r.Kind == client.ThreadReferenceKindCommit { // a commit has no state: its diff is what there is to open
				state = "commit"
				if r.DiffArtifactId != nil {
					state += ", diff " + *r.DiffArtifactId
				} else {
					state += ", diff not opened yet (hub diff open " + o.ThreadId + " " + r.Label + ")"
				}
			}
			if r.Status != nil && *r.Status != "" { // an issue (Linear, GitHub: #761): its status, the provider's own word for where it stands
				state = *r.Status
			}
			title := ""
			if r.Title != nil && *r.Title != "" {
				title = " " + preview(*r.Title, 80)
			}
			p.f("  %s %s%s%s\n", r.Label, state, title, liveNote(r))
		}
		if o.LiveEvents != nil && !*o.LiveEvents {
			p.f("  (no live events: the webhook of GitHub or Linear doesn't reach the hub, so these states are fetched every few minutes)\n")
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

// renderFields prints the Overview's own fields (#548): its version and when and by whom it last changed, the status shown
// (and what the agent said when the facts overrule it), the goal, decisions, open points and steps. Without any it says
// how to set them.
func renderFields(p *printer, thread string, o client.OverviewContent, now time.Time) {
	shown := string(o.Status)
	if o.AgentStatus != o.Status && o.Version > 0 {
		shown += " (agent said " + string(o.AgentStatus) + ")"
	}
	if o.Version == 0 || o.UpdatedAt == nil {
		p.f("Overview: %s, nothing set yet (an agent sets it: hub overview set %s --goal …)\n", shown, thread)
		return
	}
	by := ""
	if o.UpdatedBy != nil {
		by = " by @" + o.UpdatedBy.Handle
	}
	p.f("Overview (version %d, updated %s ago%s): %s\n", o.Version, age(now.Sub(*o.UpdatedAt)), by, shown)
	if o.Goal != "" {
		p.f("  Goal: %s\n", o.Goal)
	}
	if len(o.Decisions) > 0 {
		p.f("  Decisions:\n")
		for _, d := range o.Decisions {
			ref := ""
			if d.MessageId != nil {
				ref = " (" + *d.MessageId + ")"
			}
			p.f("    - %s%s\n", d.Text, ref)
		}
	}
	if len(o.OpenPoints) > 0 {
		p.f("  Open points:\n")
		for _, pt := range o.OpenPoints {
			owner := ""
			if pt.Owner != nil {
				owner = " (@" + pt.Owner.Handle + ")"
			}
			p.f("    [%s] %s%s\n", pt.State, pt.Text, owner)
		}
	}
	if len(o.Steps) > 0 {
		p.f("  Steps:\n")
		for _, st := range o.Steps {
			p.f("    [%s] %s\n", st.State, st.Title)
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
	case "reference_linked":
		return "linked " + e.Title + by
	case "agent_state":
		return "agent " + state + by
	case "thread_closed":
		return "thread " + e.Title
	case "overview_updated":
		what := "overview updated"
		if state != "" {
			what = "overview set " + state
		}
		if e.Title != "" {
			return what + by + ": " + title
		}
		return what + by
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

// liveNote is who opened a reference and who was asked to review it, when the org's connection knows it (ADR-0037); it is
// outside text, shown as data.
func liveNote(r client.ThreadReference) string {
	if r.Provider != nil && *r.Provider == "linear" { // an issue: who it is assigned to and how urgent
		var parts []string
		if r.Assignee != nil {
			parts = append(parts, "assigned to "+*r.Assignee)
		}
		if r.Priority != nil && *r.Priority != "No priority" {
			parts = append(parts, *r.Priority+" priority")
		}
		if r.Source != nil && *r.Source == client.ThreadReferenceSourceFetch {
			parts = append(parts, "fetched")
		}
		if len(parts) == 0 {
			return ""
		}
		return " (" + strings.Join(parts, ", ") + ")"
	}
	if r.Author == nil {
		return ""
	}
	note := " (by " + *r.Author
	if r.Reviewers != nil && len(*r.Reviewers) > 0 {
		note += ", review asked of " + strings.Join(*r.Reviewers, ", ")
	}
	if r.Ci != nil {
		note += ", " + ciNote(*r.Ci)
	}
	if r.Source != nil && *r.Source == client.ThreadReferenceSourceFetch {
		note += ", fetched"
	}
	return note + ")"
}

// ciNote is a pull request's CI as "CI running 3/5", "CI passed 5/5" or "CI failed 2 of 5".
func ciNote(c client.ThreadReferenceCI) string {
	switch c.State {
	case "running":
		return fmt.Sprintf("CI running %d/%d", c.Done, c.Total)
	case "failed":
		return fmt.Sprintf("CI failed %d of %d", c.Failed, c.Total)
	}
	return fmt.Sprintf("CI %s %d/%d", c.State, c.Done, c.Total)
}
