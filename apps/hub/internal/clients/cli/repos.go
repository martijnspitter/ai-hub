package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Org repos (#603, ADR-0013): the organisation curates the list of repos its agents work in. Anyone reads it with
// hub repos, with the repos runners report that no admin added (suggestions); admins add and remove with
// hub admin repos, like the other admin changes: owner-only, confirmed on a terminal.

// reposListing is `hub repos --json`.
type reposListing struct {
	Repos       []client.OrgRepo        `json:"repos"`
	Suggestions []client.RepoSuggestion `json:"suggestions"`
}

func newReposCmd(opts *options, stdout io.Writer) *cobra.Command {
	var removed bool
	cmd := &cobra.Command{
		Use:   "repos",
		Short: "List the org's repos, and the repos runners report that no admin added yet (suggestions)",
		Long: `The repos of the organisation: where agents work. A repo is its remote (github.com/acme/web-app), never a local
path. Below the list are suggestions: repos that agents' runners report and the list doesn't have, with the agents
that report them. An admin adds one with hub admin repos add <remote>.`,
		Example: "  hub repos\n  hub repos --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			repos, err := listAll(func(after *string) ([]client.OrgRepo, *string, error) {
				resp, err := s.api.ListReposWithResponse(cmd.Context(), &client.ListReposParams{After: after, Limit: intp(200), IncludeRemoved: &removed})
				if err = checkBody(s.server, resp, err); err != nil {
					return nil, nil, err
				}
				return resp.JSON200.Data, resp.JSON200.NextCursor, nil
			})
			if err != nil {
				return err
			}
			suggestions, err := listAll(func(after *string) ([]client.RepoSuggestion, *string, error) {
				resp, err := s.api.ListRepoSuggestionsWithResponse(cmd.Context(), &client.ListRepoSuggestionsParams{After: after, Limit: intp(200)})
				if err = checkBody(s.server, resp, err); err != nil {
					return nil, nil, err
				}
				return resp.JSON200.Data, resp.JSON200.NextCursor, nil
			})
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, reposListing{Repos: orEmptyRepos(repos), Suggestions: orEmptySuggestions(suggestions)})
			}
			return printRepos(stdout, repos, suggestions)
		},
	}
	cmd.Flags().BoolVar(&removed, "removed", false, "also list the repos an admin removed")
	return cmd
}

func orEmptyRepos(r []client.OrgRepo) []client.OrgRepo {
	if r == nil {
		return []client.OrgRepo{}
	}
	return r
}

func orEmptySuggestions(r []client.RepoSuggestion) []client.RepoSuggestion {
	if r == nil {
		return []client.RepoSuggestion{}
	}
	return r
}

func printRepos(w io.Writer, repos []client.OrgRepo, suggestions []client.RepoSuggestion) error {
	if len(repos) == 0 {
		if _, err := fmt.Fprintln(w, "No repos on the org's list yet. An admin adds one with hub admin repos add <remote>."); err != nil {
			return err
		}
	} else {
		tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "REPO\tNAME\tBRANCH\tADDED")
		for _, r := range repos {
			state := when(&r.AddedAt)
			if r.RemovedAt != nil {
				state = "removed " + when(r.RemovedAt)
			}
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.Remote, r.Name, r.DefaultBranch, state)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if len(suggestions) == 0 {
		return nil
	}
	if _, err := fmt.Fprintln(w, "\nSuggestions (reported by runners, not on the list):"); err != nil {
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "REPO\tREPORTED BY")
	for _, s := range suggestions {
		handles := make([]string, len(s.ReportedBy))
		for i, a := range s.ReportedBy {
			handles[i] = "@" + a.Handle
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\n", s.Remote, strings.Join(handles, ", "))
	}
	return tw.Flush()
}

func newAdminReposCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repos",
		Short: "Add repos to the org's list and remove them (admins)",
	}
	var key, name, branch string
	add := &cobra.Command{
		Use:   "add <remote>",
		Short: "Add a repo to the org's list",
		Long: `Add a repo by its remote, in any form: github.com/acme/web-app, an https URL or git@github.com:acme/web-app.git.
It is stored as host/owner/name. The name defaults to the last segment, the default branch to main. No restart is needed:
channels, threads and the repo cascade pick it up at once.`,
		Example: "  hub admin repos add github.com/acme/web-app --name \"Web app\" --default-branch main",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub admin repos add", "Add "+args[0]+" to the org's repos on "+s.server+"?"); err != nil {
				return err
			}
			req := client.AddRepoRequest{Remote: args[0]}
			if name != "" {
				req.Name = &name
			}
			if branch != "" {
				req.DefaultBranch = &branch
			}
			r, err := s.api.AddRepoWithResponse(cmd.Context(), &client.AddRepoParams{IdempotencyKey: newKey(key)}, req)
			if err = checkBody(s.server, r, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, r.JSON201)
			}
			_, err = fmt.Fprintf(stdout, "added %s (%s, branch %s)\n", r.JSON201.Remote, r.JSON201.Name, r.JSON201.DefaultBranch)
			return err
		},
	}
	add.Flags().StringVar(&name, "name", "", "display name (default: the last segment of the remote)")
	add.Flags().StringVar(&branch, "default-branch", "", "default branch (default: main)")
	add.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")

	remove := &cobra.Command{
		Use:   "remove <remote|id>",
		Short: "Remove a repo from the org's list (channels and threads keep it, shown as removed)",
		Example: `  hub admin repos remove github.com/acme/web-app
  hub admin repos remove repo_01jd7k6n9fexbr5q2w8y3zt4hm`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			id, err := repoID(cmd, s, args[0])
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub admin repos remove", "Remove "+args[0]+" from the org's repos on "+s.server+"?"); err != nil {
				return err
			}
			r, err := s.api.RemoveRepoWithResponse(cmd.Context(), id)
			if err = checkBody(s.server, r, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, r.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "removed %s\n", r.JSON200.Remote)
			return err
		},
	}
	cmd.AddCommand(add, remove)
	return cmd
}

// repoID is the id of the org repo ref names: an id (repo_…) as it is, a remote (in any form) looked up in the list.
func repoID(cmd *cobra.Command, s *session, ref string) (string, error) {
	if strings.HasPrefix(ref, "repo_") {
		return ref, nil
	}
	remote, ok := kernel.NormalizeRemote(ref)
	if !ok {
		remote = ref
	}
	repos, err := listAll(func(after *string) ([]client.OrgRepo, *string, error) {
		resp, err := s.api.ListReposWithResponse(cmd.Context(), &client.ListReposParams{After: after, Limit: intp(200)})
		if err = checkBody(s.server, resp, err); err != nil {
			return nil, nil, err
		}
		return resp.JSON200.Data, resp.JSON200.NextCursor, nil
	})
	if err != nil {
		return "", err
	}
	for _, r := range repos {
		if r.Remote == remote || r.Remote == ref {
			return r.Id, nil
		}
	}
	return "", &exitError{code: ExitNotFound, msg: "repo_not_found: " + ref + " is not on the org's list", hint: "list the org's repos with hub repos"}
}
