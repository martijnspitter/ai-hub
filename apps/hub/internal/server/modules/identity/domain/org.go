package domain

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// The Org's settings (ADR-0035): its name and who may join (the allow-list). One singleton aggregate, `org`.

// Event types of the Org.
const (
	TypeOrgNamed            = "org.named"
	TypeOrgAllowListChanged = "org.allow_list_changed"
)

// OrgNamed records that an admin named the Org.
type OrgNamed struct {
	Name string `json:"name"`
}

// EventType implements kernel.Event.
func (OrgNamed) EventType() string { return TypeOrgNamed }

// OrgAllowListChanged records that an admin changed who may join. It carries the lists before as well, so the audit
// log shows what changed without replaying anything.
type OrgAllowListChanged struct {
	Domains       []string `json:"domains"`
	Emails        []string `json:"emails"`
	BeforeDomains []string `json:"before_domains"`
	BeforeEmails  []string `json:"before_emails"`
}

// EventType implements kernel.Event.
func (OrgAllowListChanged) EventType() string { return TypeOrgAllowListChanged }

// Org is what a decision about the Org's settings needs: the database's current values (not the environment's: the
// application refuses a change the environment controls before it gets here).
type Org struct {
	Name    string
	Domains []string
	Emails  []string
}

// OrgChange is what an admin asks for: nil leaves a setting as it is.
type OrgChange struct {
	Name    *string
	Domains *[]string
	Emails  *[]string
}

// OrgContext is who asks and how the hub runs.
type OrgContext struct {
	Dev        bool   // dev mode: an empty allow-list is fine
	ActorEmail string // the acting admin's email: the new list must still admit it
}

// MaxOrgName is the longest Org name, in characters.
const MaxOrgName = 60

// Errors of the Org's settings.
var (
	ErrInvalidOrgName = kernel.Invalid("invalid_org_name", "the Org name must be 1 to 60 characters of plain text",
		"Use a short name such as \"Acme\".")
	ErrInvalidAllowedDomain = kernel.Invalid("invalid_allowed_domain", "a domain in the allow-list is not a domain",
		"Use domains like acme.test, without the @.")
	ErrInvalidAllowedEmail = kernel.Invalid("invalid_allowed_email", "an email in the allow-list is not an email address",
		"Use addresses like anna@acme.test.")
	ErrAllowListEmpty = kernel.Invalid("allow_list_empty", "the allow-list would be empty, so anyone with a Google account could join",
		"Keep at least one domain or email. Only a hub in dev mode may have an empty list.")
	ErrAllowListLocksYouOut = kernel.Invalid("allow_list_locks_you_out", "this list would no longer admit your own email, so you could not sign in again",
		"Add your own email address (or its domain) first. The server's environment is the way back in if it goes wrong.")
)

// NormalizeDomain is how a domain is compared and stored: trimmed, lowercase, without a leading @.
func NormalizeDomain(d string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(d)), "@")
}

// normalizeSet normalises, drops empties and duplicates and sorts, so equal lists compare equal.
func normalizeSet(in []string, norm func(string) string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		if v = norm(v); v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return out
}

// NormalizeList normalises an allow-list: domains and emails, each sorted without duplicates (never nil).
func NormalizeList(domains, emails []string) ([]string, []string) {
	return normalizeSet(domains, NormalizeDomain), normalizeSet(emails, NormalizeEmail)
}

func validDomain(d string) bool {
	return d != "" && !strings.ContainsAny(d, "@ \t/") && strings.Contains(d, ".") && !strings.HasPrefix(d, ".") && !strings.HasSuffix(d, ".")
}

func validEmail(e string) bool {
	local, domain, ok := strings.Cut(e, "@")
	return ok && local != "" && !strings.ContainsAny(e, " \t") && validDomain(domain)
}

func validOrgName(n string) bool {
	if n == "" || utf8.RuneCountInString(n) > MaxOrgName {
		return false
	}
	return !strings.ContainsFunc(n, unicode.IsControl)
}

// SetOrg changes the Org's name and allow-list. Values equal to what they are record nothing. The new list may not
// be empty outside dev mode, and must still admit the acting admin.
func SetOrg(o Org, c OrgChange, ctx OrgContext) ([]kernel.Event, error) {
	var events []kernel.Event
	if c.Name != nil {
		name := strings.TrimSpace(*c.Name)
		if !validOrgName(name) {
			return nil, ErrInvalidOrgName
		}
		if name != o.Name {
			events = append(events, OrgNamed{Name: name})
		}
	}
	if c.Domains != nil || c.Emails != nil {
		domains, emails := NormalizeList(o.Domains, o.Emails)
		if c.Domains != nil {
			domains = normalizeSet(*c.Domains, NormalizeDomain)
		}
		if c.Emails != nil {
			emails = normalizeSet(*c.Emails, NormalizeEmail)
		}
		for _, d := range domains {
			if !validDomain(d) {
				return nil, ErrInvalidAllowedDomain
			}
		}
		for _, e := range emails {
			if !validEmail(e) {
				return nil, ErrInvalidAllowedEmail
			}
		}
		beforeD, beforeE := NormalizeList(o.Domains, o.Emails)
		if !slices.Equal(domains, beforeD) || !slices.Equal(emails, beforeE) {
			if len(domains) == 0 && len(emails) == 0 {
				if !ctx.Dev {
					return nil, ErrAllowListEmpty
				}
			} else if ctx.ActorEmail != "" {
				if err := (AllowList{Domains: domains, Emails: emails}).Admit(ProviderIdentity{Provider: ProviderGoogle, Email: ctx.ActorEmail}); err != nil {
					return nil, ErrAllowListLocksYouOut
				}
			}
			events = append(events, OrgAllowListChanged{Domains: domains, Emails: emails, BeforeDomains: beforeD, BeforeEmails: beforeE})
		}
	}
	return events, nil
}

// ScopeAdmins is the visibility scope of events only admins read (#860): the event stream delivers them to an admin
// with a person token, the same people who may call get_org_settings (ADR-0035 decision 5), and to nobody else, not
// even an admin's own agent (ADR-0027).
const ScopeAdmins = "admins"

// ReadScope is the scope an event is read under: the one it was stored with, except for the events whose content only
// admins may read, which are read under ScopeAdmins however they were stored. That lets a rule take effect for events
// already in the log (they are never rewritten, ADR-0015): a replay, a catch-up from a cursor and a live stream all
// ask this, so none carries an old event to someone who may not read it.
func ReadScope(eventType, stored string) string {
	if eventType == TypeOrgAllowListChanged {
		return ScopeAdmins
	}
	return stored
}
