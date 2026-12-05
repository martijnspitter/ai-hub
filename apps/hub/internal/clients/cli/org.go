package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The Org's name and allow-list (ADR-0035, #261): `hub admin org` shows them, `hub admin org set` changes them. The hub
// decides everything (env wins, the lock-out guards); the CLI only displays and sends.

// orgName reads the Org's name (public). It says nothing when the hub can't tell: whoami and info never fail on it.
func orgName(cmd *cobra.Command, s *session) string {
	resp, err := s.api.GetOrgWithResponse(cmd.Context())
	if err != nil || resp.JSON200 == nil {
		return ""
	}
	return resp.JSON200.Name
}

func newAdminOrgCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	show := func(cmd *cobra.Command, s *session, o client.OrgSettings) error {
		if opts.json {
			return encode(stdout, o)
		}
		_, err := fmt.Fprint(stdout, orgText(o))
		return err
	}
	cmd := &cobra.Command{
		Use:   "org",
		Short: "Show the Org's name and who may join (admins only)",
		Long: `Show the Org's name and its allow-list (the email domains and addresses that may sign in), where each comes from
(env, database or default) and how many active people the list no longer admits. Admins only, signed in as
themselves: an agent token is refused (ADR-0027). Change them with hub admin org set.`,
		Example: `  hub admin org
  hub admin org --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			resp, err := s.api.GetOrgSettingsWithResponse(cmd.Context())
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			return show(cmd, s, *resp.JSON200)
		},
	}

	var (
		name    string
		domains []string
		emails  []string
		key     string
	)
	set := &cobra.Command{
		Use:   "set",
		Short: "Name the Org and change who may join (confirmed on a terminal)",
		Long: `Name the Org and/or change its allow-list. Send only what changes: --domain and --email each REPLACE their whole
list (repeat the flag or separate with commas; --domain "" empties the list). Settings the hub's environment
controls (HUB_ALLOWED_DOMAINS, HUB_ALLOWED_EMAILS) are read-only: the hub answers 409 org_setting_env_locked.
The hub refuses a list that would be empty (outside dev mode) or no longer admit you (the problem code says which).
Removing a domain or email signs nobody out and deactivates nobody: their next sign-in is refused, and the
result says how many active people no longer match (hub admin deactivate to remove them now).
Admins only, signed in as themselves; the change is confirmed on a terminal, like hub admin role.`,
		Example: `  hub admin org set --name Acme
  hub admin org set --domain acme.test --email carol@partner.test
  hub admin org set --domain ""`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req := client.SetOrgRequest{}
			f := cmd.Flags()
			if f.Changed("name") {
				req.Name = &name
			}
			if f.Changed("domain") {
				req.Domains = &domains
			}
			if f.Changed("email") {
				req.Emails = &emails
			}
			if req.Name == nil && req.Domains == nil && req.Emails == nil {
				return &exitError{code: ExitUsage, msg: "nothing to change", hint: "pass --name, --domain and/or --email"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub admin org set", "Change the Org's settings on "+s.server+"?"+changeSummary(req)); err != nil {
				return err
			}
			current, err := s.api.GetOrgSettingsWithResponse(cmd.Context())
			if err != nil {
				return unreachable(s.server, err)
			}
			if current.JSON200 == nil {
				return problemError(current.ApplicationproblemJSONDefault, current.StatusCode())
			}
			resp, err := s.api.SetOrgWithResponse(cmd.Context(),
				&client.SetOrgParams{IfMatch: fmt.Sprintf("%q", fmt.Sprint(current.JSON200.Version)), IdempotencyKey: newKey(key)}, req)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			o := client.OrgSettings{
				Name: resp.JSON200.Name, NameSource: resp.JSON200.NameSource, Domains: resp.JSON200.Domains, Emails: resp.JSON200.Emails,
				AllowListSource: resp.JSON200.AllowListSource, UnmatchedPeople: resp.JSON200.UnmatchedPeople, Version: resp.JSON200.Version,
			}
			return show(cmd, s, o)
		},
	}
	set.Flags().StringVar(&name, "name", "", "the Org's name (1 to 60 characters)")
	set.Flags().StringSliceVar(&domains, "domain", nil, "allowed email domain, e.g. acme.test (replaces the list)")
	set.Flags().StringSliceVar(&emails, "email", nil, "allowed email address, e.g. carol@partner.test (replaces the list)")
	set.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.AddCommand(set)
	return cmd
}

func changeSummary(r client.SetOrgRequest) string {
	var parts []string
	if r.Name != nil {
		parts = append(parts, "name: "+*r.Name)
	}
	if r.Domains != nil {
		parts = append(parts, "domains: "+listOrNone(*r.Domains))
	}
	if r.Emails != nil {
		parts = append(parts, "emails: "+listOrNone(*r.Emails))
	}
	return "\n  " + strings.Join(parts, "\n  ")
}

func listOrNone(l []string) string {
	l = nonEmpty(l)
	if len(l) == 0 {
		return "(none)"
	}
	return strings.Join(l, ", ")
}

func nonEmpty(l []string) []string {
	var out []string
	for _, v := range l {
		if strings.TrimSpace(v) != "" {
			out = append(out, v)
		}
	}
	return out
}

func orgText(o client.OrgSettings) string {
	name := o.Name
	if name == "" {
		name = "(not named)"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Org %s  [%s]\n", name, o.NameSource)
	fmt.Fprintf(&b, "Allow-list  [%s]\n  domains: %s\n  emails:  %s\n", o.AllowListSource, listOrNone(o.Domains), listOrNone(o.Emails))
	if o.AllowListSource == client.Env {
		b.WriteString("  Set by the server's environment (HUB_ALLOWED_DOMAINS / HUB_ALLOWED_EMAILS): read-only here.\n")
	}
	if o.AllowListSource == client.Default {
		b.WriteString("  No list: anyone with an account the hub's login accepts may join (dev mode only).\n")
	}
	if o.UnmatchedPeople > 0 {
		fmt.Fprintf(&b, "%d active people no longer match the list: their next sign-in is refused (see hub admin users; hub admin deactivate removes them now).\n", o.UnmatchedPeople)
	}
	return b.String()
}
