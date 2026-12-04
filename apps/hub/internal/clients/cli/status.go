package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// `hub status` (#176): work in progress at a glance, the same data as the web home.

func newStatusCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Work in progress at a glance: your agent's sessions, what you wait on, who waits on you, what finished",
		Long: `Your agent's sessions (working, waiting, idle), what you and your agent wait on others for, who waits on you
(asks, wake asks, handoffs) and what finished in the last day, with the thread, repo, mode and how long, and the
thread's latest status card. States: working, waiting on a person, waiting on an agent, idle, done, failed. With --json
the same data as GET /v1/work. Answer an ask with hub ask answer; read a thread with hub read.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetWorkStatusWithResponse(cmd.Context(), &client.GetWorkStatusParams{})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderWorkStatus(stdout, *resp.JSON200, time.Now())
		},
	}
}

var workSections = []struct {
	section client.WorkSection
	title   string
}{
	{client.WorkSectionAgent, "%s's sessions"},
	{client.WorkSectionWaitingOn, "Waiting on"},
	{client.WorkSectionWaitingForMe, "Waiting on you"},
	{client.WorkSectionDone, "Done recently"},
}

func renderWorkStatus(w io.Writer, s client.WorkStatus, now time.Time) error {
	if len(s.Items) == 0 {
		_, err := fmt.Fprintf(w, "Nothing in progress. %s is idle and nobody waits on you.\n", s.Agent.DisplayName)
		return err
	}
	for _, sec := range workSections {
		var items []client.WorkItem
		for _, it := range s.Items {
			if it.Section == sec.section {
				items = append(items, it)
			}
		}
		if len(items) == 0 {
			continue
		}
		title := sec.title
		if sec.section == client.WorkSectionAgent {
			title = fmt.Sprintf(title, s.Agent.DisplayName)
		}
		if _, err := fmt.Fprintf(w, "%s\n", title); err != nil {
			return err
		}
		for _, it := range items {
			if err := renderWorkItem(w, it, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func renderWorkItem(w io.Writer, it client.WorkItem, now time.Time) error {
	where := []string{strings.ReplaceAll(string(it.State), "_", " "), "for " + age(now.Sub(it.Since))}
	if len(it.Who) > 0 {
		names := make([]string, len(it.Who))
		for i, p := range it.Who {
			names[i] = p.DisplayName
		}
		where = append(where, "("+strings.Join(names, ", ")+")")
	}
	if it.Repo != nil {
		where = append(where, *it.Repo)
	}
	if it.Mode != nil {
		where = append(where, string(*it.Mode)+" mode")
	}
	if _, err := fmt.Fprintf(w, "  %s  %s\n    %s  thread %s\n", it.Id, it.Title, strings.Join(where, " · "), it.ThreadId); err != nil {
		return err
	}
	if it.Note != nil && *it.Note != "" {
		// The session's note: why it waits, e.g. the commands a work turn was denied (#184). The hub redacted it.
		if _, err := fmt.Fprintf(w, "    note: %s\n", strings.ReplaceAll(*it.Note, "\n", "\n      ")); err != nil {
			return err
		}
	}
	if it.Status != nil {
		if _, err := fmt.Fprintf(w, "    status: %s\n", it.Status.Text); err != nil {
			return err
		}
	}
	return nil
}

// age is a duration as people say it: 5m, 2h, 3d.
func age(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "under a minute"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}
