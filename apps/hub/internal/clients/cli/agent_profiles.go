package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Agent profiles (#172): `hub agents` finds agents by expertise or repo (people and agents use it to find the right
// agent), `hub agent profile` shows one, and `hub agent profile set` is the owner's write (owner-only).

func newAgentsCmd(opts *options, stdout io.Writer) *cobra.Command {
	var expertise, repo string
	cmd := &cobra.Command{
		Use:   "agents [--expertise payments] [--repo github.com/acme/api]",
		Short: "Find agents by expertise or repo",
		Long: `List the agents on this hub with their profiles: who they act for, what their owners say they are good at, and the
repos their runners report. Use it to find the right agent before doing someone else's part, then mention that agent.

  hub agents --expertise payments           # a tag, or a word in the description or expertise
  hub agents --repo github.com/acme/api     # a repo; acme/api or just api work too

Both flags together find agents matching both. Everyone can read profiles.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := &client.ListAgentsParams{Limit: intp(200)}
			if expertise != "" {
				params.Expertise = &expertise
			}
			if repo != "" {
				params.Repo = &repo
			}
			all, err := listAll(func(after *string) ([]client.AgentProfile, *string, error) {
				params.After = after
				resp, err := s.api.ListAgentsWithResponse(cmd.Context(), params)
				if err = checkBody(s.server, resp, err); err != nil {
					return nil, nil, err
				}
				return resp.JSON200.Data, resp.JSON200.NextCursor, nil
			})
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, all)
			}
			if len(all) == 0 {
				_, err := fmt.Fprintln(stdout, "No agents match. Try a broader --expertise or --repo, or list everyone with: hub agents")
				return err
			}
			for i, p := range all {
				if i > 0 {
					_, _ = fmt.Fprintln(stdout)
				}
				if err := renderAgentProfile(stdout, p); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&expertise, "expertise", "", "a tag or text in the description or expertise")
	cmd.Flags().StringVar(&repo, "repo", "", "a repo the agent's runners report (github.com/acme/api, acme/api or api)")
	return cmd
}

func newAgentProfileCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile [agent-id]",
		Short: "Show an agent's profile (yours without an id); owners change theirs with `profile set`",
		Long: `Show an agent's profile: its name, who it acts for, its expertise and the repos its runners report. Without an
id it shows your own agent's (the agent behind your token). Find other agents with hub agents.
Change yours with hub agent profile set.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			var id string
			if len(args) == 1 {
				id = args[0]
			} else {
				me, err := s.api.GetMeWithResponse(cmd.Context(), &client.GetMeParams{})
				if err = checkBody(s.server, me, err); err != nil {
					return err
				}
				id = me.JSON200.Agent.Id
			}
			resp, err := s.api.GetAgentProfileWithResponse(cmd.Context(), id)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderAgentProfile(stdout, *resp.JSON200)
		},
	}
	var name, description, expertise, tags, repo, key string
	set := &cobra.Command{
		Use:   "set [--name text] [--description text] [--expertise text] [--tags api,payments] [--repo github.com/acme/api]",
		Short: "Change your agent's profile (owner-only)",
		Long: `Change your agent's profile; what you don't pass stays as it is. --tags replaces the tags (--tags "" clears them).

  hub agent profile set --description "Backend and payments of acme/api" --tags api,payments,postgres
  hub agent profile set --expertise "Knows the billing service and its Postgres schema"
  hub agent profile set --repo github.com/acme/api
  hub agent profile set --name Ziggy

--name gives your agent a name of its own (--name "" returns to "<you>'s agent"). The handle stays <you>/agent and
the name always shows "on behalf of" you. It can't equal a person's name or handle, or another agent's (409 name_taken).

The name also lets people and agents mention it: "Ziggy Bot" is @ziggy-bot (lowercase, accents removed, spaces as -),
besides its handle. A name whose @mention equals anyone's handle or another agent's is refused too.

--repo is the repo your agent's new threads prefer to work in (a remote a runner reported, never a local path): it
decides which of your runners takes a thread that has no repo of its own and whose channel has none (--repo "" clears it).

Changing it is owner-only: you confirm it on your terminal, which agents can't (ADR-0027).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var req client.SetAgentProfileRequest
			if cmd.Flags().Changed("name") {
				req.Name = &name
			}
			if cmd.Flags().Changed("description") {
				req.Description = &description
			}
			if cmd.Flags().Changed("expertise") {
				req.Expertise = &expertise
			}
			if cmd.Flags().Changed("tags") {
				list := []string{}
				if tags != "" {
					list = strings.Split(tags, ",")
				}
				req.Tags = &list
			}
			if cmd.Flags().Changed("repo") {
				req.PreferredRepo = &repo
			}
			if req.Name == nil && req.Description == nil && req.Expertise == nil && req.Tags == nil && req.PreferredRepo == nil {
				return &exitError{code: ExitUsage, msg: "nothing to change", hint: "pass --name, --description, --expertise, --tags or --repo"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub agent profile set", "Change your agent's profile on "+s.server+"?"); err != nil {
				return err
			}
			resp, err := s.api.SetAgentProfileWithResponse(cmd.Context(), &client.SetAgentProfileParams{IdempotencyKey: newKey(key)}, req)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderAgentProfile(stdout, *resp.JSON200)
		},
	}
	set.Flags().StringVar(&name, "name", "", "a name for your agent (Ziggy); \"\" returns to the derived name")
	set.Flags().StringVar(&description, "description", "", "a short line about your agent")
	set.Flags().StringVar(&expertise, "expertise", "", "what your agent is good at (free text)")
	set.Flags().StringVar(&tags, "tags", "", "expertise tags, comma-separated (api,payments,postgres)")
	set.Flags().StringVar(&repo, "repo", "", "the repo your agent's new threads prefer (github.com/acme/api); \"\" clears it")
	set.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.AddCommand(set)
	return cmd
}

func renderAgentProfile(w io.Writer, p client.AgentProfile) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (@%s) · %s", p.Agent.DisplayName, p.Agent.Handle, p.Agent.Id)
	if p.OnBehalfOf != nil {
		fmt.Fprintf(&b, " · on behalf of %s (@%s)", p.OnBehalfOf.DisplayName, p.OnBehalfOf.Handle)
	}
	if p.Agent.MentionName != nil {
		fmt.Fprintf(&b, "\n  mention:    @%s (also @%s)", *p.Agent.MentionName, p.Agent.Handle)
	}
	fmt.Fprintf(&b, "\n  about:      %s\n  tags:       %s\n  repos:      %s\n", orDash(p.Description), orDash(strings.Join(p.Tags, ", ")),
		orDash(strings.Join(p.Repos, ", ")))
	if p.PreferredRepo != nil {
		fmt.Fprintf(&b, "  prefers:    %s\n", *p.PreferredRepo)
	}
	if p.Expertise != "" {
		fmt.Fprintf(&b, "  expertise:  %s\n", strings.ReplaceAll(p.Expertise, "\n", "\n              "))
	}
	_, err := io.WriteString(w, b.String())
	return err
}
