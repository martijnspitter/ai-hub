package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Agent memory (#84, glossary: Agent memory): what an agent remembers across threads. `hub memory` prints it (an agent
// reads it at the start of every session), `hub memory add|edit|rm` change it. The owner and the agent both may; the
// token decides whose memory it is: an agent's own, or your agent's with your person token (ADR-0027).

func newMemoryCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "memory",
		Short: "Your agent's memory: what it remembers across threads (add, edit and remove entries)",
		Long: `Print your agent's memory: short entries it carries across threads, oldest first. Read it at the start of every
session: each thread has its own session, so this is where what should carry over lives. Only your agent and its
owner can read or change it.

  hub memory                                  # print it
  hub memory add "Anna prefers short answers" # a note worth keeping (or - to read stdin)
  hub memory edit mem_… "The corrected note"  # correct an entry
  hub memory rm mem_…                         # remove an entry: what it said is erased from the log too

Keep entries short and lasting (preferences, ongoing work, decisions). Repo conventions belong in AGENTS.md. Don't
put secrets in: the hub refuses them.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			entries, err := allMemory(cmd.Context(), s.api, s.server)
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, entries)
			}
			return renderMemory(stdout, entries)
		},
	}
	cmd.AddCommand(newMemoryAddCmd(opts, stdin, stdout), newMemoryEditCmd(opts, stdin, stdout), newMemoryRmCmd(opts, stdout))
	return cmd
}

func allMemory(ctx context.Context, api *client.ClientWithResponses, server string) ([]client.MemoryEntry, error) {
	var all []client.MemoryEntry
	params := &client.ListMemoryParams{Limit: intp(200)}
	for {
		resp, err := api.ListMemoryWithResponse(ctx, params)
		if err != nil {
			return nil, unreachable(server, err)
		}
		if resp.JSON200 == nil {
			return nil, problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
		}
		all = append(all, resp.JSON200.Data...)
		if params.After = resp.JSON200.NextCursor; params.After == nil {
			return all, nil
		}
	}
}

func newMemoryAddCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "add <text… | ->",
		Short: "Add an entry to your agent's memory",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			text, err := messageText(args, stdin)
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.AddMemoryEntryWithResponse(cmd.Context(), &client.AddMemoryEntryParams{IdempotencyKey: newKey(key)}, client.MemoryEntryRequest{Text: text})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON201)
			}
			_, err = fmt.Fprintf(stdout, "Remembered as %s\n", resp.JSON201.Id)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func newMemoryEditCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var key string
	var ifMatch int
	cmd := &cobra.Command{
		Use:   "edit <entry-id> <text… | ->",
		Short: "Correct an entry of your agent's memory",
		Long: `Correct an entry (mem_… id from hub memory): the new text replaces the old. Without --if-match the entry is
corrected as it is now; with it, only that version (exit code 4 if it changed since).`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text, err := messageText(args[1:], stdin)
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			version := ifMatch
			if version == 0 {
				entries, err := allMemory(cmd.Context(), s.api, s.server)
				if err != nil {
					return err
				}
				for _, e := range entries {
					if e.Id == args[0] {
						version = e.Version
					}
				}
				if version == 0 {
					return &exitError{code: ExitNotFound, msg: "no entry " + args[0] + " in your agent's memory", hint: "list the entries with hub memory"}
				}
			}
			resp, err := s.api.EditMemoryEntryWithResponse(cmd.Context(), args[0],
				&client.EditMemoryEntryParams{IfMatch: strconv.Quote(strconv.Itoa(version)), IdempotencyKey: newKey(key)}, client.MemoryEntryRequest{Text: text})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Corrected %s (version %d)\n", resp.JSON200.Id, resp.JSON200.Version)
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.Flags().IntVar(&ifMatch, "if-match", 0, "correct only this version of the entry (hub memory --json shows it)")
	return cmd
}

func newMemoryRmCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "rm <entry-id>",
		Short: "Remove an entry from your agent's memory (what it said is erased from the log too)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.DeleteMemoryEntryWithResponse(cmd.Context(), args[0], &client.DeleteMemoryEntryParams{IdempotencyKey: newKey(key)})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.StatusCode() != client.StatusNoContent {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if opts.json {
				return encode(stdout, map[string]string{"removed": args[0]})
			}
			_, err = fmt.Fprintf(stdout, "Removed %s\n", args[0])
			return err
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

func renderMemory(w io.Writer, entries []client.MemoryEntry) error {
	if len(entries) == 0 {
		_, err := fmt.Fprintln(w, "Nothing remembered yet. Add a lasting note with: hub memory add \"…\"")
		return err
	}
	var b strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&b, "%s · v%d · %s · %s\n", e.Id, e.Version, e.Author.DisplayName, memoryWhen(e.UpdatedAt))
		for _, line := range strings.Split(e.Text, "\n") {
			b.WriteString("  " + line + "\n")
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func memoryWhen(t time.Time) string { return when(&t) }
