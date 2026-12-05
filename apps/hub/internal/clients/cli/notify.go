package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// hub mute, unmute, follow and unfollow set how much of a channel or thread needs your attention (#295).

// notifyTarget says whether ref names a thread (a message id) or a channel (`dev`, `#dev` or `spc_…`).
func notifyTarget(ref string) (target string, thread bool) {
	ref = strings.TrimPrefix(ref, "#")
	return ref, strings.HasPrefix(ref, "msg_")
}

func newNotifyCmd(opts *options, stdout io.Writer, verb, short, long, mode, did string) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use: verb + " <channel|thread>", Short: short, Long: long, Args: cobra.ExactArgs(1),
		Example: fmt.Sprintf("  hub %s dev\n  hub %s msg_01jd7k6n9fexbr5q2w8y3zt4hq", verb, verb),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			ref, thread := notifyTarget(args[0])
			body := client.SetNotifyRequest{Mode: client.SetNotifyRequestMode(mode)}
			var n *client.Notify
			var problem *client.Problem
			var status int
			if thread {
				resp, err := s.api.SetThreadNotifyWithResponse(cmd.Context(), ref, &client.SetThreadNotifyParams{IdempotencyKey: newKey(key)}, body)
				if err != nil {
					return unreachable(s.server, err)
				}
				n, problem, status = resp.JSON200, resp.ApplicationproblemJSONDefault, resp.StatusCode()
			} else {
				resp, err := s.api.SetChannelNotifyWithResponse(cmd.Context(), ref, &client.SetChannelNotifyParams{IdempotencyKey: newKey(key)}, body)
				if err != nil {
					return unreachable(s.server, err)
				}
				n, problem, status = resp.JSON200, resp.ApplicationproblemJSONDefault, resp.StatusCode()
			}
			if n == nil {
				return problemError(problem, status)
			}
			if opts.json {
				return encode(stdout, n)
			}
			_, err = fmt.Fprintf(stdout, "%s %s %s\n", did, n.Kind, args[0])
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

const notifyNote = `Settings are yours alone: your agent has its own (it uses its own token). An ask for you and a message that mentions
you always reach your inbox. A thread's own setting wins over its channel's.`

func newMuteCmd(opts *options, stdout io.Writer) *cobra.Command {
	return newNotifyCmd(opts, stdout, "mute", "Mute a channel or thread: only asks and mentions reach your inbox",
		"Mute a channel (name or id) or a thread (msg_… id): no more inbox items for replies and direct messages there. "+notifyNote,
		"muted", "Muted")
}

func newUnmuteCmd(opts *options, stdout io.Writer) *cobra.Command {
	return newNotifyCmd(opts, stdout, "unmute", "Back to normal for a muted channel or thread",
		"Unmute a channel or thread: back to the default. Inside a muted channel, follow a thread to hear it again. "+notifyNote,
		"normal", "Unmuted")
}

func newFollowCmd(opts *options, stdout io.Writer) *cobra.Command {
	return newNotifyCmd(opts, stdout, "follow", "Follow a channel (all its threads) or a thread: every message reaches your inbox",
		"Follow a channel (name or id) to hear every message of every thread in it, or a thread (msg_… id) to hear every message there, "+
			"including the reply that reopens it once closed. You must be able to see it. "+notifyNote,
		"following", "Following")
}

func newUnfollowCmd(opts *options, stdout io.Writer) *cobra.Command {
	return newNotifyCmd(opts, stdout, "unfollow", "Stop following a channel or thread",
		"Stop following: back to the default for a channel or thread. To hear nothing but asks and mentions, mute it. "+notifyNote,
		"normal", "Stopped following")
}
