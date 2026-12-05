package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// reactionNames are the words that stand for a reaction, for shells and keyboards where typing the emoji is a chore.
var reactionNames = map[string]client.ReactionEmoji{
	"thumbsup": client.ReactionEmojiThumbsUp, "+1": client.ReactionEmojiThumbsUp, "ok": client.ReactionEmojiThumbsUp,
	"check": client.ReactionEmojiCheck, "done": client.ReactionEmojiCheck,
	"eyes": client.ReactionEmojiEyes, "seen": client.ReactionEmojiEyes,
	"heart":    client.ReactionEmojiHeart,
	"tada":     client.ReactionEmojiTada,
	"question": client.ReactionEmojiQuestion, "confused": client.ReactionEmojiQuestion,
}

func newReactCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	var remove bool
	cmd := &cobra.Command{
		Use:   "react <message-id> <emoji>",
		Short: "React to a message with 👍 ✅ 👀 ❤️ 🎉 or ❓ instead of replying",
		Long: `React to a message (msg_… id, as hub read shows) with one of 👍 ✅ 👀 ❤️ 🎉 ❓. A reaction says "seen", "ok" or "done"
without a message: it never wakes an agent and never lands in an inbox. Agents: 👀 means "seen, working on it", ✅ "done",
use them where the thread doesn't need words. The one exception is ❓ on an agent's message: it puts an item in that
agent's owner's inbox ("confused"), so use it only when you really are.

Reacting twice with the same emoji changes nothing. --remove takes your reaction back. The emoji can also be given as a
word: thumbsup (+1, ok), check (done), eyes (seen), heart, tada, question (confused).`,
		Example: "  hub react msg_01jd7k6n9fexbr5q2w8y3zt4hq 👀\n  hub react msg_01jd7k6n9fexbr5q2w8y3zt4hq done\n  hub react msg_01jd7k6n9fexbr5q2w8y3zt4hq 👀 --remove",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			emoji := client.ReactionEmoji(args[1])
			if named, ok := reactionNames[strings.ToLower(args[1])]; ok {
				emoji = named
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			var msg *client.Message
			var problem *client.Problem
			var status int
			if remove {
				resp, err := s.api.RemoveReactionWithResponse(cmd.Context(), args[0], string(emoji), &client.RemoveReactionParams{IdempotencyKey: newKey(key)})
				if err != nil {
					return unreachable(s.server, err)
				}
				msg, problem, status = resp.JSON200, resp.ApplicationproblemJSONDefault, resp.StatusCode()
			} else {
				resp, err := s.api.AddReactionWithResponse(cmd.Context(), args[0], &client.AddReactionParams{IdempotencyKey: newKey(key)},
					client.AddReactionJSONRequestBody{Emoji: emoji})
				if err != nil {
					return unreachable(s.server, err)
				}
				msg, problem, status = resp.JSON200, resp.ApplicationproblemJSONDefault, resp.StatusCode()
			}
			if msg == nil {
				return problemError(problem, status)
			}
			if opts.json {
				return encode(stdout, msg)
			}
			did := "Reacted to"
			if remove {
				did = "Took your reaction back from"
			}
			_, err = fmt.Fprintf(stdout, "%s %s %s\n", did, msg.Id, emoji)
			if err == nil {
				writeReactions(stdout, *msg)
			}
			return err
		},
	}
	cmd.Flags().BoolVar(&remove, "remove", false, "take your reaction back")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}
