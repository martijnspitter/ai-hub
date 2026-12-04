package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The "Get started" checklist (#260, docs/design/onboarding.md): the same list the web shows, for people who live in
// the terminal. The hub ticks it from what happened and supplies the commands (its URL and version); this only prints it.

// onboardingLabels name the items by key. A key this CLI doesn't know (a newer hub) prints as it is.
var onboardingLabels = map[string]string{
	"signed_in":     "Sign in",
	"hub_login":     "Install hub and sign in with hub login",
	"runner":        "Connect your machine (hub daemon login, then hub daemon)",
	"first_message": "Message your agent",
	"first_answer":  "Get your agent's answer",
	"profile":       "Describe your agent",
	"channel":       "Join a channel",
	"invite":        "Invite your team (admins)",
}

func newOnboardingCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "onboarding",
		Short: "Show your \"Get started\" checklist",
		Long: `Show your "Get started" checklist: what is left to do before your agent answers you from your own machine.

Its items tick themselves from what happens on the hub (you signed in with hub login, a machine was connected, you
messaged your agent, it answered), so it is the same whether you used the web, the terminal or the TUI. The commands
come from your hub, with its URL filled in. Only your own checklist exists: an agent token is refused. Dismiss it in
the web app.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetOnboardingWithResponse(cmd.Context())
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderOnboarding(stdout, s.server, *resp.JSON200)
		},
	}
}

func renderOnboarding(w io.Writer, server string, o client.Onboarding) error {
	if o.HubUrl == "" {
		o.HubUrl = server
	}
	required, done := 0, 0
	for _, it := range o.Items {
		if it.Required {
			required++
			if it.Done {
				done++
			}
		}
	}
	switch {
	case o.Done:
		fmt.Fprintf(w, "You're all set on %s: %d of %d steps done.\n", o.HubUrl, done, required)
	default:
		fmt.Fprintf(w, "Get started on %s: %d of %d steps done.\n", o.HubUrl, done, required)
	}
	if o.Dismissed {
		fmt.Fprintln(w, "(dismissed: the web app no longer shows it)")
	}
	more := false
	for _, it := range o.Items {
		if !it.Required && !more {
			fmt.Fprintln(w, "\nMore")
			more = true
		}
		mark := "[ ]"
		if it.Done {
			mark = "[x]"
		}
		label, ok := onboardingLabels[it.Key]
		if !ok {
			label = it.Key
		}
		fmt.Fprintf(w, "  %s %s\n", mark, label)
		if it.Done {
			continue
		}
		for _, c := range it.Commands {
			fmt.Fprintf(w, "        $ %s\n", c.Command)
		}
	}
	return nil
}
