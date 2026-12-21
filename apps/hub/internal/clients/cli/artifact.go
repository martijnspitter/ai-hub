package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func newArtifactCmd(opts *options, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "artifact",
		Short: "Read or withdraw what a thread keeps beside its messages (designs)",
		Long: `An artifact is content a thread keeps beside its messages: immutable, with an art_… id, posted by hub design post.
A design is one (kind design, an HTML page). A new version is a new artifact that supersedes the old one.`,
	}
	cmd.AddCommand(newArtifactGetCmd(opts, stdout), newArtifactWithdrawCmd(opts, stdout))
	return cmd
}

func newArtifactGetCmd(opts *options, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get <art_…> [--json]",
		Short: "Print an artifact's content (so > file.html starts the next version), or with --json its metadata and versions",
		Long: `Print the content of an artifact, exactly as it was posted, on stdout: redirect it to start the next version of a design.
Any message id's art_… is in what hub read shows under a design card. With --json it prints the metadata and the version
chain instead (oldest first, the artifact itself included, withdrawn ones listed): { "artifact": {…}, "versions": […] }.
A withdrawn artifact's content is erased (exit code 3, artifact_withdrawn). On a terminal the content is shown with control
characters made visible; redirected, it is written byte for byte.`,
		Example: `  hub artifact get art_01jd7k6n9fexbr5q2w8y3zt4hb > b.html
  hub artifact get art_01jd7k6n9fexbr5q2w8y3zt4hb --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if opts.json {
				resp, err := s.api.GetArtifactWithResponse(cmd.Context(), args[0])
				if err = checkBody(s.server, resp, err); err != nil {
					return err
				}
				return encode(stdout, resp.JSON200)
			}
			resp, err := s.api.GetArtifactContentWithResponse(cmd.Context(), args[0], &client.GetArtifactContentParams{})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.StatusCode() != client.StatusOK {
				return problemOfResponse(resp)
			}
			_, err = opts.contentOut(stdout).Write(resp.Body)
			return err
		},
	}
	return cmd
}

func newArtifactWithdrawCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "withdraw <art_…>",
		Short: "Take back an artifact: its content is erased and its card shows it as withdrawn",
		Long: `Withdraw an artifact you posted: its content is erased (the metadata stays, so a card still names it as withdrawn), and it
can't be the base of a new version. Its author, the author's agent, the agent's owner or an org admin may. Nothing posted in a
thread can be taken back from people who already opened it.

A session withdraws only in a turn its owner started: this is an agent-scope operation, like hub close (a turn someone else
woke you for gets 403 token_scope: ask your owner).`,
		Example: "  hub artifact withdraw art_01jd7k6n9fexbr5q2w8y3zt4hb",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.WithdrawArtifactWithResponse(cmd.Context(), args[0], &client.WithdrawArtifactParams{IdempotencyKey: newKey(key)})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Withdrew %s (%s) in thread %s: its content is erased\n", resp.JSON200.Id, resp.JSON200.Name, resp.JSON200.ThreadId)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// artifactProblems are the problem codes of artifacts and design cards that no HTTP status says enough about: the hub
// answers 422, and the CLI separates "fix what you sent" (usage) from "the state doesn't allow it" (conflict), and
// what is gone (410) from what never was.
var artifactProblems = map[string]int{
	"invalid_artifact": ExitUsage, "artifact_too_large": ExitUsage, "invalid_diff": ExitUsage, "diff_too_large": ExitUsage, "invalid_supersedes": ExitUsage, "invalid_comparison": ExitUsage, "github_unavailable": ExitUnavailable,
	"card_artifact_not_in_thread": ExitUsage, "card_artifact_wrong_kind": ExitUsage,
	"artifact_thread_full": ExitConflict, "supersedes_withdrawn": ExitConflict, "card_artifact_withdrawn": ExitConflict,
	"artifact_withdrawn": ExitNotFound, "artifact_content_missing": ExitNotFound,
	// hub diff open (#445, #850): a link that is none, or that the thread doesn't hold.
	"invalid_pull_request_link": ExitUsage, "pull_request_not_in_thread": ExitUsage, "invalid_commit_link": ExitUsage, "commit_not_in_thread": ExitUsage,
}

// contentOut is where an artifact's content goes: byte for byte when stdout is redirected (a file, a pipe), through
// the sanitizer on a terminal, where control characters from someone else's page would act.
func (o *options) contentOut(sanitized io.Writer) io.Writer {
	if o.raw == nil || o.sys.isTerminal != nil && o.sys.isTerminal(o.raw) {
		return sanitized
	}
	return o.raw
}
