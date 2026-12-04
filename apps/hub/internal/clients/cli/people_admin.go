package cli

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// People management (#97): admins deactivate and reactivate people, make or remove admins, and list and revoke
// people's tokens. The hub refuses agent tokens for all of it (ADR-0027), and every change is confirmed on a
// terminal (confirmOwnerAction).

func newAdminUsersCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "users",
		Short: "List people with their role and whether they are deactivated",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			var all []client.User
			var after *string
			for {
				resp, err := s.api.ListUsersWithResponse(cmd.Context(), &client.ListUsersParams{After: after, Limit: intp(200)})
				if err != nil {
					return unreachable(s.server, err)
				}
				if resp.JSON200 == nil {
					return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
				}
				all = append(all, resp.JSON200.Data...)
				if after = resp.JSON200.NextCursor; after == nil {
					break
				}
			}
			if opts.json {
				return encode(stdout, all)
			}
			tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, "HANDLE\tNAME\tEMAIL\tROLE\tSTATE")
			for _, u := range all {
				_, _ = fmt.Fprintf(tw, "@%s\t%s\t%s\t%s\t%s\n", u.Handle, u.DisplayName, u.Email, u.Role, userState(u))
			}
			return tw.Flush()
		},
	}
}

func userState(u client.User) string {
	if u.DeactivatedAt != nil {
		return "deactivated " + when(u.DeactivatedAt)
	}
	return "active"
}

func newPeopleAdminCmds(opts *options, stdin io.Reader, stdout, stderr io.Writer) []*cobra.Command {
	// changeUser runs a change to a person after the admin confirms it, and prints the person.
	changeUser := func(command, question string, call func(s *session) (*client.User, *client.Problem, int, error)) error {
		s, err := newSession(opts)
		if err != nil {
			return err
		}
		if err := confirmOwnerAction(opts, stdin, stderr, command, question+" on "+s.server+"?"); err != nil {
			return err
		}
		u, problem, status, err := call(s)
		if err != nil {
			return unreachable(s.server, err)
		}
		if u == nil {
			return problemError(problem, status)
		}
		if opts.json {
			return encode(stdout, u)
		}
		_, err = fmt.Fprintf(stdout, "@%s (%s): %s, %s\n", u.Handle, u.DisplayName, u.Role, userState(*u))
		return err
	}
	var key string

	deactivate := &cobra.Command{
		Use:   "deactivate <person>",
		Short: "Deactivate a person: their tokens, web sessions and agent stop working at once",
		Long: `Deactivate a person (by handle or id): every token they have is revoked (CLI, web sessions and their agent's
tokens), they can't sign in again, and their agent gets no inbox items. Their messages stay. The hub's only
active admin can't be deactivated. Undo it with hub admin reactivate.`,
		Example: "  hub admin deactivate bob",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return changeUser("hub admin deactivate", "Deactivate @"+args[0]+" and revoke all their tokens", func(s *session) (*client.User, *client.Problem, int, error) {
				r, err := s.api.DeactivateUserWithResponse(cmd.Context(), args[0], &client.DeactivateUserParams{IdempotencyKey: newKey(key)})
				if err != nil {
					return nil, nil, 0, err
				}
				return r.JSON200, r.ApplicationproblemJSONDefault, r.StatusCode(), nil
			})
		},
	}
	reactivate := &cobra.Command{
		Use:     "reactivate <person>",
		Short:   "Let a deactivated person sign in again (their old tokens stay revoked)",
		Example: "  hub admin reactivate bob",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return changeUser("hub admin reactivate", "Reactivate @"+args[0], func(s *session) (*client.User, *client.Problem, int, error) {
				r, err := s.api.ReactivateUserWithResponse(cmd.Context(), args[0], &client.ReactivateUserParams{IdempotencyKey: newKey(key)})
				if err != nil {
					return nil, nil, 0, err
				}
				return r.JSON200, r.ApplicationproblemJSONDefault, r.StatusCode(), nil
			})
		},
	}
	role := &cobra.Command{
		Use:   "role <person> <admin|member>",
		Short: "Make a person an admin or a member (the hub keeps at least one active admin)",
		Example: `  hub admin role bob admin
  hub admin role anna member`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return changeUser("hub admin role", "Make @"+args[0]+" "+args[1], func(s *session) (*client.User, *client.Problem, int, error) {
				r, err := s.api.SetUserRoleWithResponse(cmd.Context(), args[0], &client.SetUserRoleParams{IdempotencyKey: newKey(key)},
					client.SetUserRoleRequest{Role: client.SetUserRoleRequestRole(args[1])})
				if err != nil {
					return nil, nil, 0, err
				}
				return r.JSON200, r.ApplicationproblemJSONDefault, r.StatusCode(), nil
			})
		},
	}
	for _, c := range []*cobra.Command{deactivate, reactivate, role} {
		c.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	}

	tokens := &cobra.Command{
		Use:   "tokens <person>",
		Short: "List a person's tokens: sign-ins (CLI, web sessions) and their agent's tokens",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			var all []client.ApiToken
			var after *string
			for {
				resp, err := s.api.ListUserTokensWithResponse(cmd.Context(), args[0], &client.ListUserTokensParams{After: after, Limit: intp(200)})
				if err != nil {
					return unreachable(s.server, err)
				}
				if resp.JSON200 == nil {
					return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
				}
				all = append(all, resp.JSON200.Data...)
				if after = resp.JSON200.NextCursor; after == nil {
					break
				}
			}
			if opts.json {
				return encode(stdout, all)
			}
			tw := tabwriter.NewWriter(stdout, 0, 2, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, "ID\tKIND\tNAME\tCREATED\tLAST USED\tEXPIRES")
			for _, t := range all {
				_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", t.Id, t.Kind, t.Name, when(&t.CreatedAt), when(t.LastUsedAt),
					t.ExpiresAt.Local().Format("2006-01-02"))
			}
			if err := tw.Flush(); err != nil {
				return err
			}
			_, err = fmt.Fprintf(stdout, "(revoke with hub admin revoke %s <id>, or all with --all)\n", args[0])
			return err
		},
	}

	var all bool
	revoke := &cobra.Command{
		Use:   "revoke <person> (<token-id> | --all)",
		Short: "Revoke one of a person's tokens, or all of them; they stop working at once",
		Example: `  hub admin revoke bob tok_01jd7k6n9fexbr5q2w8y3zt4hz
  hub admin revoke bob --all`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if all == (len(args) == 2) {
				return &exitError{code: ExitUsage, msg: "name one token or pass --all", hint: "list their tokens with hub admin tokens " + args[0]}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			what := "all tokens of @" + args[0]
			if !all {
				what = "token " + args[1] + " of @" + args[0]
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub admin revoke", "Revoke "+what+" on "+s.server+"?"); err != nil {
				return err
			}
			var status int
			var problem *client.Problem
			if all {
				r, err := s.api.RevokeUserTokensWithResponse(cmd.Context(), args[0])
				if err != nil {
					return unreachable(s.server, err)
				}
				status, problem = r.StatusCode(), r.ApplicationproblemJSONDefault
			} else {
				r, err := s.api.RevokeUserTokenWithResponse(cmd.Context(), args[0], args[1])
				if err != nil {
					return unreachable(s.server, err)
				}
				status, problem = r.StatusCode(), r.ApplicationproblemJSONDefault
			}
			if status != client.StatusNoContent {
				return problemError(problem, status)
			}
			if opts.json {
				return encode(stdout, map[string]string{"revoked": what})
			}
			_, err = fmt.Fprintf(stdout, "Revoked %s.\n", what)
			return err
		},
	}
	revoke.Flags().BoolVar(&all, "all", false, "revoke every token of the person, and their agent's runners")
	return []*cobra.Command{deactivate, reactivate, role, tokens, revoke}
}
