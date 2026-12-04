package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Swarms (#175): your agent starts sub-agents on your machine to work a job in parallel and orchestrates them.
// `hub swarm status` is for you and your agent alike; starting, adding and stopping are for the agent.

func newSwarmCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "swarm",
		Short: "Swarms: your agent runs sub-agents in a swarm channel (start, add, status, stop)",
		Long: `A swarm is your personal agent and the sub-agents it runs together on one piece of work. Each sub-agent is a
session on your agent's runner, in its own worktree, on the sub-agent model of the daemon (--sub-agent-model). They work
tasks (hub tasks): the lead creates them, sub-agents claim and complete them. Only the swarm writes in the swarm channel,
which is in no channel list and archived when the swarm stops; you read it from your agent's thread or here.

  hub swarm start "Migrate the billing tests" --max-sub-agents 3      # your agent: opens the swarm and its channel
  hub swarm add swm_… "Port the invoice tests"                        # your agent: one more sub-agent, with its brief
  hub swarm add swm_… - <<'EOF'                                       # the brief from stdin, as with post and reply
  hub swarm status                                                    # swarms at work, their sub-agents and cost
  hub swarm status swm_… --stopped
  hub swarm stop swm_… --sub-agent 2                                  # your agent: stop one sub-agent
  hub swarm stop swm_…                                                # your agent: the work is done

Starting, adding and stopping need your agent's token (sub-agents are your agent's: nobody else directs them). Starting and
adding also need the swarm key (HUB_SWARM_KEY) that hub daemon gives only your agent's own work-mode turns: talk mode,
handoff work and sub-agents have none, so they can't start sub-agents that run with your rights.`,
	}
	cmd.AddCommand(newSwarmStartCmd(opts, stdout), newSwarmAddCmd(opts, stdin, stdout), newSwarmStatusCmd(opts, stdout), newSwarmStopCmd(opts, stdout))
	return cmd
}

// swarmKey is the swarm key hub daemon gives only an agent's own work-mode turns (HUB_SWARM_KEY): the hub refuses to
// start a swarm, or add to one, without the right one.
func swarmKey() *string {
	if key := os.Getenv("HUB_SWARM_KEY"); key != "" {
		return &key
	}
	return nil
}

func newSwarmStartCmd(opts *options, stdout io.Writer) *cobra.Command {
	var max int
	var key string
	cmd := &cobra.Command{
		Use:   "start <title> [--max-sub-agents n]",
		Short: "Start a swarm for a job (your agent)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			req := client.StartSwarmRequest{Title: args[0]}
			if max > 0 {
				req.MaxSubAgents = &max
			}
			resp, err := s.api.StartSwarmWithResponse(cmd.Context(), &client.StartSwarmParams{IdempotencyKey: newKey(key), HubSwarmKey: swarmKey()}, req)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputSwarms(opts, stdout, false, []client.Swarm{*resp.JSON201}, resp.JSON201)
		},
	}
	cmd.Flags().IntVar(&max, "max-sub-agents", 0, "at most this many sub-agents at work at once (capped by the hub's limit)")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newSwarmAddCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var key string
	var long bool
	cmd := &cobra.Command{
		Use:   "add <swarm-id> <brief|->",
		Short: "Add a sub-agent with its brief (your agent); - reads the brief from stdin",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			brief, err := messageText(args[1:], stdin)
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.AddSubAgentWithResponse(cmd.Context(), args[0], &client.AddSubAgentParams{IdempotencyKey: newKey(key), HubSwarmKey: swarmKey()},
				client.AddSubAgentRequest{Brief: brief})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputSwarms(opts, stdout, long, []client.Swarm{*resp.JSON201}, resp.JSON201)
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.Flags().BoolVar(&long, "long", false, "show every sub-agent's whole brief, not its first line")
	return cmd
}

func newSwarmStopCmd(opts *options, stdout io.Writer) *cobra.Command {
	var subAgent int
	var key string
	var long bool
	cmd := &cobra.Command{
		Use:   "stop <swarm-id> [--sub-agent n]",
		Short: "Stop a sub-agent, or the swarm and archive its channel (your agent)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			req := client.StopSwarmRequest{}
			if subAgent > 0 {
				req.SubAgent = &subAgent
			}
			resp, err := s.api.StopSwarmWithResponse(cmd.Context(), args[0], &client.StopSwarmParams{IdempotencyKey: newKey(key)}, req)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputSwarms(opts, stdout, long, []client.Swarm{*resp.JSON200}, resp.JSON200)
		},
	}
	cmd.Flags().BoolVar(&long, "long", false, "show every sub-agent's whole brief, not its first line")
	cmd.Flags().IntVar(&subAgent, "sub-agent", 0, "stop only this sub-agent (its number)")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newSwarmStatusCmd(opts *options, stdout io.Writer) *cobra.Command {
	var stopped, long bool
	cmd := &cobra.Command{
		Use:   "status [swarm-id] [--stopped]",
		Short: "Swarms at work, their sub-agents and what they cost",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if len(args) == 1 {
				resp, err := s.api.GetSwarmWithResponse(cmd.Context(), args[0], &client.GetSwarmParams{})
				if err != nil {
					return unreachable(s.server, err)
				}
				if resp.JSON200 == nil {
					return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
				}
				return outputSwarms(opts, stdout, long, []client.Swarm{*resp.JSON200}, resp.JSON200)
			}
			states := []client.SwarmState{client.SwarmStateWorking}
			if stopped {
				states = []client.SwarmState{client.SwarmStateStopped}
			}
			var all []client.Swarm
			params := &client.ListSwarmsParams{State: &states, Limit: intp(100)}
			for {
				resp, err := s.api.ListSwarmsWithResponse(cmd.Context(), params)
				if err != nil {
					return unreachable(s.server, err)
				}
				if resp.JSON200 == nil {
					return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
				}
				all = append(all, resp.JSON200.Data...)
				if params.After = resp.JSON200.NextCursor; params.After == nil {
					break
				}
			}
			return outputSwarms(opts, stdout, long, all, all)
		},
	}
	cmd.Flags().BoolVar(&stopped, "stopped", false, "list stopped swarms instead of those at work")
	cmd.Flags().BoolVar(&long, "long", false, "show every sub-agent's whole brief, not its first line")
	return cmd
}

// outputSwarms prints swarms as text, or as JSON: one value for a single swarm, a list otherwise.
func outputSwarms(opts *options, stdout io.Writer, long bool, swarms []client.Swarm, asJSON any) error {
	if opts.json {
		return encode(stdout, asJSON)
	}
	if len(swarms) == 0 {
		_, err := fmt.Fprintln(stdout, "No swarms. Your agent starts one with: hub swarm start \"<job>\" (stopped swarms: hub swarm status --stopped)")
		return err
	}
	for _, sw := range swarms {
		if _, err := fmt.Fprintf(stdout, "%s  %s  %s  (channel %s, up to %d sub-agents)\n", sw.Id, sw.State, sw.Title, sw.ChannelId, sw.MaxSubAgents); err != nil {
			return err
		}
		for _, a := range sw.SubAgents {
			line := fmt.Sprintf("  %s  %s  thread %s  %s", a.Label, a.State, a.ThreadId, briefText(a.Brief, long))
			if a.CostUsd != nil {
				line += fmt.Sprintf("  $%.2f", *a.CostUsd)
			}
			if a.InputTokens != nil || a.OutputTokens != nil {
				line += "  tokens " + tokens(a.InputTokens) + " in, " + tokens(a.OutputTokens) + " out"
			}
			if _, err := fmt.Fprintln(stdout, line); err != nil {
				return err
			}
		}
	}
	return nil
}

func tokens(n *int) string {
	if n == nil {
		return "?"
	}
	return strconv.Itoa(*n)
}

// briefText is a brief's first line, or all of it with --long; briefs run to pages.
func briefText(brief string, long bool) string {
	brief = strings.TrimSpace(brief)
	if long {
		return brief
	}
	first, rest, multi := strings.Cut(brief, "\n")
	first = strings.TrimSpace(first)
	if multi && strings.TrimSpace(rest) != "" {
		first += " …"
	}
	return first
}
