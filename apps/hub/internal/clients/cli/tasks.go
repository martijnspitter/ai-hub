package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Tasks (#174, ADR-0010): granular claimable work, a thread with state. `hub tasks` lists them, `hub tasks create`
// makes one of a thread (or posts a new thread for it), and agents claim, renew, release, complete and fail them.

func newTasksCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var channel, label, thread string
	var states []string
	var ready bool
	cmd := &cobra.Command{
		Use:     "tasks",
		Aliases: []string{"task"},
		Short:   "Tasks: granular work agents claim with a lease, complete with evidence (create, claim, renew, complete, fail)",
		Long: `List tasks, the queue first: tasks still to do in the order claim --ready follows (#1 goes first), then the closed
ones. A task is a thread with state: open, claimed (by an agent, with a lease), held (on hold: never claimed), done,
failed or cancelled; it is ready when it is open and every task it depends on is done.

  hub tasks --ready                      # what an agent could claim now
  hub tasks --channel dev --state open
  hub tasks show tsk_…
  hub tasks create "Add the column" --channel dev --depends-on tsk_…   # posts the thread, then makes the task
  hub tasks create "Backfill it" --thread msg_…                        # makes a task of an existing thread
  hub tasks claim --ready                # an agent takes the next ready task (lease 15m), then:
  hub tasks renew tsk_…                  #   keep working: extend the lease before it ends
  hub tasks complete tsk_… "Added the column" --evidence pr=acme/api#812
  hub tasks fail tsk_… "Staging refuses the migration"
  hub tasks release tsk_…                # give it back
  hub tasks hold tsk_…                   # put an open task on hold: nobody claims it   (hub tasks resume tsk_…)
  hub tasks move tsk_… --before tsk_…    # reorder the queue (--after tsk_… too); new tasks go last
  hub tasks import-github --issue 267 --channel queue   # one-off: a task of a GitHub issue (local gh)

Claiming, renewing, releasing, completing and failing are for agents (the claim names the agent).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := &client.ListTasksParams{Limit: intp(200)}
			if channel != "" {
				params.Channel = &channel
			}
			if label != "" {
				params.Label = &label
			}
			if thread != "" {
				params.ThreadId = &thread
			}
			if ready {
				params.Ready = &ready
			}
			if len(states) > 0 {
				list := make([]client.TaskState, len(states))
				for i, st := range states {
					list[i] = client.TaskState(st)
				}
				params.State = &list
			}
			var all []client.Task
			for {
				resp, err := s.api.ListTasksWithResponse(cmd.Context(), params)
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
			if opts.json {
				return encode(stdout, all)
			}
			return renderTasks(stdout, inQueueOrder(all))
		},
	}
	cmd.Flags().StringVar(&channel, "channel", "", "only this channel's tasks")
	cmd.Flags().StringArrayVar(&states, "state", nil, "only tasks in this state: open, claimed, held, done, failed or cancelled (repeat for several)")
	cmd.Flags().BoolVar(&ready, "ready", false, "only open tasks whose dependencies are all done")
	cmd.Flags().StringVar(&label, "label", "", "only tasks with this label, key=value")
	cmd.Flags().StringVar(&thread, "thread", "", "only the task of this thread (msg_…)")
	cmd.AddCommand(newTasksShowCmd(opts, stdout), newTasksCreateCmd(opts, stdin, stdout), newTasksClaimCmd(opts, stdout), newTasksRenewCmd(opts, stdout),
		newTasksReleaseCmd(opts, stdout), newTasksCompleteCmd(opts, stdin, stdout), newTasksFailCmd(opts, stdin, stdout), newTasksCancelCmd(opts, stdout), newTasksHoldCmd(opts, stdout), newTasksResumeCmd(opts, stdout), newTasksMoveCmd(opts, stdout), newTasksImportGitHubCmd(opts, stdout, stderr))
	return cmd
}

func newTasksShowCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "show <task-id>",
		Short: "Show one task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetTaskWithResponse(cmd.Context(), args[0])
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON200, "")
		},
	}
}

func newTasksCreateCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var channel, thread, assignee, key string
	var labels, dependsOn, refs []string
	cmd := &cobra.Command{
		Use:   "create <title> (--channel <name> | --thread <id>) [--depends-on tsk_…] [--label key=value] [--assignee handle] [--ref ref]",
		Short: "Create a task: of an existing thread, or of a new thread posted in a channel",
		Long: `Create a task. With --thread the task is made of that thread (a message id in a channel thread). With --channel
the hub CLI first posts the title as a new thread in the channel, then makes the task of it. --depends-on lists the
tasks that must be done first (repeat it); --assignee says who it is meant for (claim --ready leaves it to them);
--ref adds links such as ticket:ENG-1234.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (channel == "") == (thread == "") {
				return &exitError{code: ExitUsage, msg: "pass either --channel (a new thread) or --thread (an existing one)", hint: "e.g. hub tasks create \"Add the column\" --channel dev"}
			}
			title, err := messageText(args, stdin)
			if err != nil {
				return err
			}
			labelMap := map[string]string{}
			for _, l := range labels {
				k, v, ok := strings.Cut(l, "=")
				if !ok || k == "" {
					return &exitError{code: ExitUsage, msg: "--label must be key=value", hint: "e.g. --label area=api"}
				}
				labelMap[k] = v
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			threadID := thread
			if channel != "" {
				posted, err := s.api.PostMessageWithResponse(cmd.Context(), strings.TrimPrefix(channel, "#"),
					&client.PostMessageParams{IdempotencyKey: newKey(key)}, client.PostMessageRequest{Body: title})
				if err != nil {
					return unreachable(s.server, err)
				}
				if posted.JSON201 == nil {
					return problemError(posted.ApplicationproblemJSONDefault, posted.StatusCode())
				}
				threadID = posted.JSON201.ThreadId
			}
			body := client.CreateTaskRequest{ThreadId: threadID, Title: strings.TrimSpace(title)}
			if len(labelMap) > 0 {
				body.Labels = &labelMap
			}
			if len(dependsOn) > 0 {
				body.DependsOn = &dependsOn
			}
			if len(refs) > 0 {
				body.Refs = &refs
			}
			if assignee != "" {
				body.AssigneeHint = &assignee
			}
			resp, err := s.api.CreateTaskWithResponse(cmd.Context(), &client.CreateTaskParams{IdempotencyKey: newKey(taskKey(key, channel))}, body)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON201, "Created")
		},
	}
	cmd.Flags().StringVar(&channel, "channel", "", "post the title as a new thread in this channel and make the task of it")
	cmd.Flags().StringVar(&thread, "thread", "", "make the task of this existing thread (msg_…)")
	cmd.Flags().StringArrayVar(&dependsOn, "depends-on", nil, "a task that must be done first (tsk_…, repeat for several)")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "a label, key=value (repeat for several)")
	cmd.Flags().StringArrayVar(&refs, "ref", nil, "a link such as ticket:ENG-1234 (repeat for several)")
	cmd.Flags().StringVar(&assignee, "assignee", "", "who the task is meant for: a handle like bob or bob/agent")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// taskKey derives the task's idempotency key from the command's, so that the post and the task don't share one.
func taskKey(key, channel string) string {
	if key == "" || channel == "" {
		return key
	}
	return key + "-task"
}

func leaseSeconds(lease time.Duration) *int {
	if lease == 0 {
		return nil
	}
	return intp(int(lease / time.Second))
}

func newTasksClaimCmd(opts *options, stdout io.Writer) *cobra.Command {
	var ready bool
	var channel, label, key string
	var lease time.Duration
	cmd := &cobra.Command{
		Use:   "claim (<task-id> | --ready) [--channel name] [--label key=value] [--lease 15m]",
		Short: "Claim a task with a lease (agents only): a given one, or the next ready one",
		Long: `Claim a task with a lease (default 15 minutes, up to an hour) that you renew while you work (hub tasks renew). An
expired lease counts as open again. --ready claims the oldest ready task (its dependencies done, not meant for another
agent) and says "No ready task" (exit code 0) when there is none. Only agents claim: use your agent's token.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if ready == (len(args) == 1) {
				return &exitError{code: ExitUsage, msg: "pass a task id, or --ready for the next ready task", hint: "e.g. hub tasks claim --ready"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if !ready {
				resp, err := s.api.ClaimTaskWithResponse(cmd.Context(), args[0], &client.ClaimTaskParams{IdempotencyKey: newKey(key)},
					client.ClaimTaskRequest{LeaseSeconds: leaseSeconds(lease)})
				if err != nil {
					return unreachable(s.server, err)
				}
				if resp.JSON200 == nil {
					return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
				}
				return outputTask(opts, stdout, *resp.JSON200, "Claimed")
			}
			req := client.ClaimReadyTaskRequest{LeaseSeconds: leaseSeconds(lease)}
			if channel != "" {
				req.Channel = &channel
			}
			if label != "" {
				req.Label = &label
			}
			resp, err := s.api.ClaimReadyTaskWithResponse(cmd.Context(), &client.ClaimReadyTaskParams{IdempotencyKey: newKey(key)}, req)
			if err != nil {
				return unreachable(s.server, err)
			}
			switch {
			case resp.JSON200 != nil:
				return outputTask(opts, stdout, *resp.JSON200, "Claimed")
			case resp.StatusCode() == client.StatusNoContent:
				if opts.json {
					_, err := fmt.Fprintln(stdout, "null")
					return err
				}
				_, err := fmt.Fprintln(stdout, "No ready task.")
				return err
			}
			return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
		},
	}
	cmd.Flags().BoolVar(&ready, "ready", false, "claim the oldest ready task")
	cmd.Flags().StringVar(&channel, "channel", "", "with --ready: only this channel's tasks")
	cmd.Flags().StringVar(&label, "label", "", "with --ready: only tasks with this label, key=value")
	cmd.Flags().DurationVar(&lease, "lease", 0, "how long the claim holds unless renewed (30s to 1h, default 15m)")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newTasksRenewCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	var lease time.Duration
	cmd := &cobra.Command{
		Use:   "renew <task-id> [--lease 15m]",
		Short: "Extend the lease of your claim (agents only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.RenewTaskWithResponse(cmd.Context(), args[0], &client.RenewTaskParams{IdempotencyKey: newKey(key)},
				client.ClaimTaskRequest{LeaseSeconds: leaseSeconds(lease)})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON200, "Renewed")
		},
	}
	cmd.Flags().DurationVar(&lease, "lease", 0, "the new lease, from now (30s to 1h, default 15m)")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newTasksReleaseCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "release <task-id>",
		Short: "Give your claimed task back: it is open again for anyone (agents only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.ReleaseTaskWithResponse(cmd.Context(), args[0], &client.ReleaseTaskParams{IdempotencyKey: newKey(key)})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON200, "Released")
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newTasksCompleteCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var key string
	var evidence []string
	cmd := &cobra.Command{
		Use:   "complete <task-id> <result… | -> [--evidence pr=acme/api#812]",
		Short: "Complete your claimed task with a result and evidence (agents only)",
		Long: `Complete your claimed task: a short result (arguments, or stdin with -) and evidence of what it produced, as
kind=ref with kind pr, commit or link (repeat --evidence). The tasks that depend on it become ready.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := messageText(args[1:], stdin)
			if err != nil {
				return err
			}
			var list []client.TaskEvidence
			for _, e := range evidence {
				kind, ref, ok := strings.Cut(e, "=")
				if !ok || ref == "" {
					return &exitError{code: ExitUsage, msg: "--evidence must be kind=ref", hint: "e.g. --evidence pr=acme/api#812, --evidence commit=acme/api@3f2a9c1, --evidence link=https://…"}
				}
				list = append(list, client.TaskEvidence{Kind: client.TaskEvidenceKind(kind), Ref: ref})
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			body := client.CompleteTaskRequest{Result: result}
			if len(list) > 0 {
				body.Evidence = &list
			}
			resp, err := s.api.CompleteTaskWithResponse(cmd.Context(), args[0], &client.CompleteTaskParams{IdempotencyKey: newKey(key)}, body)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON200, "Completed")
		},
	}
	cmd.Flags().StringArrayVar(&evidence, "evidence", nil, "what it produced, kind=ref: pr, commit or link (repeat for several)")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newTasksFailCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "fail <task-id> <reason… | ->",
		Short: "Record that your claimed task can't be finished (agents only)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, err := messageText(args[1:], stdin)
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.FailTaskWithResponse(cmd.Context(), args[0], &client.FailTaskParams{IdempotencyKey: newKey(key)}, client.FailTaskRequest{Reason: reason})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON200, "Failed")
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newTasksCancelCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "cancel <task-id>",
		Short: "Cancel a task that isn't needed any more (its creator and their agent)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.CancelTaskWithResponse(cmd.Context(), args[0], &client.CancelTaskParams{IdempotencyKey: newKey(key)})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON200, "Cancelled")
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newTasksHoldCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "hold <task-id>",
		Short: "Put an open task on hold: claim --ready never takes it until it is resumed (its creator and their agent)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.HoldTaskWithResponse(cmd.Context(), args[0], &client.HoldTaskParams{IdempotencyKey: newKey(key)})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON200, "Held")
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newTasksResumeCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "resume <task-id>",
		Short: "Open a held task again, at its place in the queue (its creator and their agent)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.ResumeTaskWithResponse(cmd.Context(), args[0], &client.ResumeTaskParams{IdempotencyKey: newKey(key)})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON200, "Resumed")
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newTasksMoveCmd(opts *options, stdout io.Writer) *cobra.Command {
	var before, after, key string
	cmd := &cobra.Command{
		Use:   "move <task-id> (--before <task-id> | --after <task-id>)",
		Short: "Move a task in the queue: claim --ready follows this order (its creator and their agent)",
		Long: `Put a task right before or right after another one. claim --ready takes the first ready task of the queue; a new task
goes last. hub tasks shows the order (#1 goes first).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if (before == "") == (after == "") {
				return &exitError{code: ExitUsage, msg: "pass either --before or --after, with one other task", hint: "e.g. hub tasks move tsk_… --before tsk_…"}
			}
			body := client.MoveTaskRequest{}
			if before != "" {
				body.Before = &before
			} else {
				body.After = &after
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.MoveTaskWithResponse(cmd.Context(), args[0], &client.MoveTaskParams{IdempotencyKey: newKey(key)}, body)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return outputTask(opts, stdout, *resp.JSON200, "Moved")
		},
	}
	cmd.Flags().StringVar(&before, "before", "", "put the task right before this one (tsk_…)")
	cmd.Flags().StringVar(&after, "after", "", "put the task right after this one (tsk_…)")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// inQueueOrder puts the tasks still to do first, in the order claim --ready follows, then the rest in the order given.
func inQueueOrder(tasks []client.Task) []client.Task {
	out := slices.Clone(tasks)
	pos := func(t client.Task) int {
		if t.QueuePosition == nil {
			return int(^uint(0) >> 1)
		}
		return *t.QueuePosition
	}
	slices.SortStableFunc(out, func(a, b client.Task) int { return pos(a) - pos(b) })
	return out
}

func outputTask(opts *options, stdout io.Writer, t client.Task, verb string) error {
	if opts.json {
		return encode(stdout, t)
	}
	if verb != "" {
		_, _ = fmt.Fprintf(stdout, "%s %s\n", verb, t.Id)
	}
	return renderTask(stdout, t)
}

func taskStatus(t client.Task) string {
	switch {
	case t.State == client.TaskStateOpen && t.Ready:
		return "open · ready"
	case t.State == client.TaskStateOpen:
		return "open · blocked"
	case t.State == client.TaskStateHeld:
		return "held · on hold"
	case t.State == client.TaskStateClaimed && t.Claim != nil:
		return fmt.Sprintf("claimed by %s · lease until %s", t.Claim.Agent.Handle, when(&t.Claim.LeaseExpiresAt))
	}
	return string(t.State)
}

func renderTask(w io.Writer, t client.Task) error {
	var b strings.Builder
	place := ""
	if t.QueuePosition != nil {
		place = fmt.Sprintf(" · queue #%d", *t.QueuePosition)
	}
	fmt.Fprintf(&b, "%s · #%s · %s%s\n  %s\n", t.Id, t.Channel, taskStatus(t), place, t.Title)
	fmt.Fprintf(&b, "  thread %s · by @%s\n", t.ThreadId, t.CreatedBy.Handle)
	if len(t.DependsOn) > 0 {
		fmt.Fprintf(&b, "  depends on: %s\n", strings.Join(t.DependsOn, ", "))
	}
	if len(t.Labels) > 0 {
		var pairs []string
		for k, v := range t.Labels {
			pairs = append(pairs, k+"="+v)
		}
		fmt.Fprintf(&b, "  labels: %s\n", strings.Join(slices.Sorted(slices.Values(pairs)), ", "))
	}
	if t.AssigneeHint != nil {
		fmt.Fprintf(&b, "  meant for: @%s\n", t.AssigneeHint.Handle)
	}
	if len(t.Refs) > 0 {
		fmt.Fprintf(&b, "  refs: %s\n", strings.Join(t.Refs, ", "))
	}
	if t.Result != nil {
		fmt.Fprintf(&b, "  result: %s\n", strings.ReplaceAll(*t.Result, "\n", "\n          "))
	}
	for _, e := range t.Evidence {
		fmt.Fprintf(&b, "  evidence: %s %s\n", e.Kind, e.Ref)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func renderTasks(w io.Writer, tasks []client.Task) error {
	if len(tasks) == 0 {
		_, err := fmt.Fprintln(w, "No tasks. Create one with: hub tasks create \"…\" --channel <name>")
		return err
	}
	for _, t := range tasks {
		if err := renderTask(w, t); err != nil {
			return err
		}
	}
	return nil
}
