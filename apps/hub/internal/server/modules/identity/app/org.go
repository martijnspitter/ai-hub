package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// The Org's settings (ADR-0035): its name and who may join. The allow-list comes from the environment when that sets
// one (env wins, per setting), else from the database; the name is the database's only.

// Where a setting's value comes from.
const (
	SourceEnv      = "env"
	SourceDatabase = "database"
	SourceDefault  = "default"
)

// Errors of the Org's settings.
var (
	ErrOrgEnvLocked = kernel.Conflict("org_setting_env_locked", "the allow-list is set by the server's environment (HUB_ALLOWED_DOMAINS / HUB_ALLOWED_EMAILS)",
		"Change those variables and restart the hub, or unset them to manage the list here.")
	ErrOrgVersionMismatch = kernel.PreconditionFailed("org_version_mismatch", "the Org's settings changed since you read them",
		"Read them again (GET /v1/admin/org) and send the current version as If-Match.")
)

// OrgSettings is the Org's settings as they are in effect.
type OrgSettings struct {
	Name            string
	NameSource      string
	Domains         []string
	Emails          []string
	AllowListSource string
	UnmatchedPeople int // active people the effective list no longer admits
	Version         int // of the stored settings: the If-Match of SetOrg
}

// envList is the allow-list the server's environment sets: empty when it sets none.
func (s *Service) envList() (domain.AllowList, bool) {
	d, e := domain.NormalizeList(s.allow.Domains, s.allow.Emails)
	return domain.AllowList{Domains: d, Emails: e}, len(d) > 0 || len(e) > 0
}

// effective is the stored settings with the environment's allow-list applied.
func (s *Service) effective(ctx context.Context, q *store.Queries, row store.OrgSettingsRow) (OrgSettings, error) {
	out := OrgSettings{Name: row.Name, NameSource: SourceDefault, Version: int(row.Version)}
	if row.Name != "" {
		out.NameSource = SourceDatabase
	}
	out.Domains, out.Emails = domain.NormalizeList(row.Domains, row.Emails)
	out.AllowListSource = SourceDefault
	if env, ok := s.envList(); ok {
		out.Domains, out.Emails, out.AllowListSource = env.Domains, env.Emails, SourceEnv
	} else if len(out.Domains) > 0 || len(out.Emails) > 0 {
		out.AllowListSource = SourceDatabase
	}
	if len(out.Domains) > 0 || len(out.Emails) > 0 {
		list := domain.AllowList{Domains: out.Domains, Emails: out.Emails}
		emails, err := q.ActiveUserEmails(ctx)
		if err != nil {
			return OrgSettings{}, err
		}
		for _, email := range emails {
			if list.Admit(domain.ProviderIdentity{Provider: domain.ProviderGoogle, Email: email}) != nil {
				out.UnmatchedPeople++
			}
		}
	}
	return out, nil
}

// EffectiveAllowList is who may sign in right now: the environment's list when it sets one, else the database's.
// SignIn asks it on every sign-in, so a change applies at once.
func (s *Service) EffectiveAllowList(ctx context.Context) (domain.AllowList, error) {
	if env, ok := s.envList(); ok {
		return env, nil
	}
	row, err := s.q.OrgSettings(ctx)
	if err != nil {
		return domain.AllowList{}, err
	}
	return domain.AllowList{Domains: row.Domains, Emails: row.Emails}, nil
}

// OrgName is the Org's name, empty until an admin names it. Public.
func (s *Service) OrgName(ctx context.Context) (string, error) {
	row, err := s.q.OrgSettings(ctx)
	return row.Name, err
}

// GetOrgSettings returns the Org's settings. Admins only.
func (s *Service) GetOrgSettings(ctx context.Context, a auth.Actor) (OrgSettings, error) {
	if err := s.RequireAdmin(ctx, a); err != nil {
		return OrgSettings{}, err
	}
	row, err := s.q.OrgSettings(ctx)
	if err != nil {
		return OrgSettings{}, err
	}
	return s.effective(ctx, s.q, row)
}

// SetOrg changes the Org's name and/or allow-list; ifMatch is the version the caller read. Admins only, and the
// handler refuses anything but a person token (the spec marks the operation x-person-only). It returns the settings
// as they are now and the seq of the last event written (0 when nothing changed).
func (s *Service) SetOrg(ctx context.Context, a auth.Actor, idemKey string, ifMatch int, c domain.OrgChange) (OrgSettings, int64, error) {
	if _, locked := s.envList(); locked && (c.Domains != nil || c.Emails != nil) {
		if err := s.RequireAdmin(ctx, a); err != nil {
			return OrgSettings{}, 0, err
		}
		return OrgSettings{}, 0, ErrOrgEnvLocked
	}
	out, err := eventstore.Execute(ctx, s.events, a.Command("set_org", idemKey, eventstore.HashRequest(ifMatch, c.Name, c.Domains, c.Emails)),
		func(ctx context.Context, tx pgx.Tx) (eventstore.Decision[string], error) {
			q := store.New(tx)
			if err := requireAdmin(ctx, q, a); err != nil {
				return eventstore.Decision[string]{}, err
			}
			row, err := q.LockOrgSettings(ctx)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			if int(row.Version) != ifMatch {
				return eventstore.Decision[string]{}, ErrOrgVersionMismatch
			}
			me, err := q.UserByID(ctx, a.UserID)
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			events, err := domain.SetOrg(
				domain.Org{Name: row.Name, Domains: row.Domains, Emails: row.Emails}, c,
				domain.OrgContext{Dev: s.dev, ActorEmail: me.Email})
			if err != nil {
				return eventstore.Decision[string]{}, err
			}
			out := identityEvents(events)
			for i := range out {
				// The name is public (org-wide); the allow-list holds emails, which only admins see (ADR-0035
				// decisions 7 and 9): scoped to the acting admin's unit, so no member's stream carries it. Admins
				// read it from the audit log, which reads by type.
				if _, ok := events[i].(domain.OrgAllowListChanged); ok {
					out[i].Scope = auth.ActorScope(a.UserID)
				}
			}
			return eventstore.Decision[string]{Events: out}, nil
		})
	if err != nil {
		return OrgSettings{}, 0, err
	}
	row, err := s.q.OrgSettings(ctx)
	if err != nil {
		return OrgSettings{}, 0, err
	}
	settings, err := s.effective(ctx, s.q, row)
	return settings, out.LastSeq, err
}
