// Package domain holds the identity rules: who may sign in, who joins, which handles they get, that every person
// has exactly one personal agent (ADR-0005), and that every login with their verified email leads to that one
// person. Pure: no IO.
package domain

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/martijnspitter/ai-hub/internal/platform/kernel"
)

// Event types.
const (
	TypeUserJoined      = "user.joined"
	TypeAgentRegistered = "agent.registered"
	TypeLoginLinked     = "user.login_linked"
)

// Login providers.
const (
	ProviderDev    = "dev"    // dev login, dev mode only (ADR-0011)
	ProviderGoogle = "google" // Google (OIDC)
)

// UserJoined records a person's first sign-in; Provider and Subject are their first login identity.
type UserJoined struct {
	UserID      string `json:"user_id"`
	Handle      string `json:"handle"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url,omitempty"`
	Role        string `json:"role"`
	Provider    string `json:"provider"`
	Subject     string `json:"subject"`
}

// EventType implements kernel.Event.
func (UserJoined) EventType() string { return TypeUserJoined }

// LoginLinked records that a person signed in with a new login identity whose verified email is theirs: one
// person, however they sign in.
type LoginLinked struct {
	UserID   string `json:"user_id"`
	Provider string `json:"provider"`
	Subject  string `json:"subject"`
	Email    string `json:"email"`
}

// EventType implements kernel.Event.
func (LoginLinked) EventType() string { return TypeLoginLinked }

// AgentRegistered records a new agent identity.
type AgentRegistered struct {
	AgentID     string `json:"agent_id"`
	Kind        string `json:"kind"`
	Handle      string `json:"handle"`
	DisplayName string `json:"display_name"`
	OwnerUserID string `json:"owner_user_id,omitempty"`
}

// EventType implements kernel.Event.
func (AgentRegistered) EventType() string { return TypeAgentRegistered }

// Roles.
const (
	RoleAdmin  = "admin"
	RoleMember = "member"
)

// ProviderIdentity is what a login provider vouches for.
type ProviderIdentity struct {
	Provider      string // ProviderDev, ProviderGoogle
	Subject       string // the provider's stable id for this person
	Email         string
	EmailVerified bool   // the provider checked that the person owns Email (dev login trusts it: dev mode only)
	HostedDomain  string // Google Workspace domain (the `hd` claim), if any
	DisplayName   string
	AvatarURL     string
}

// JoinState is what the decision needs to know about the world.
type JoinState struct {
	AlreadyJoined bool            // this login identity has signed in before
	EmailOwner    string          // the person who already has this email, if any
	FirstUser     bool            // nobody has joined yet: this person becomes admin (ADR-0011)
	TakenHandles  map[string]bool // handles equal to or starting with the preferred handle
}

// NewIDs are the ids to use if the person is new (generated outside so decisions stay deterministic).
type NewIDs struct {
	UserID  string
	AgentID string
}

// ErrEmailNotVerified is returned for a login whose provider hasn't verified the email address.
var ErrEmailNotVerified = kernel.Forbidden("email_not_verified", "the login provider has not verified this email address",
	"Verify your email address with your login provider (e.g. your Google account), then sign in again.")

// Join signs a person in. The first sign-in creates the person and their personal agent, atomically. A new login
// identity whose verified email belongs to someone who already joined is linked to them, so a person keeps one
// identity (and one agent) whichever way they sign in. Later sign-ins change nothing.
func Join(s JoinState, id ProviderIdentity, ids NewIDs) ([]kernel.Event, error) {
	if s.AlreadyJoined {
		return nil, nil
	}
	email := NormalizeEmail(id.Email)
	local, domainPart, ok := strings.Cut(email, "@")
	if !ok || local == "" || !strings.Contains(domainPart, ".") {
		return nil, kernel.Invalid("invalid_email", "the email address is not valid", "Use a full address such as anna@acme.test.")
	}
	if !id.EmailVerified {
		return nil, ErrEmailNotVerified
	}
	if s.EmailOwner != "" {
		return []kernel.Event{LoginLinked{UserID: s.EmailOwner, Provider: id.Provider, Subject: id.Subject, Email: email}}, nil
	}
	name := strings.TrimSpace(id.DisplayName)
	if name == "" {
		name = local
	}
	role := RoleMember
	if s.FirstUser {
		role = RoleAdmin
	}
	handle := PickHandle(PreferredHandle(id), s.TakenHandles)
	return []kernel.Event{
		UserJoined{
			UserID: ids.UserID, Handle: handle, Email: email, DisplayName: name, AvatarURL: id.AvatarURL,
			Role: role, Provider: id.Provider, Subject: id.Subject,
		},
		AgentRegistered{
			AgentID: ids.AgentID, Kind: "personal", Handle: AgentHandle(handle),
			DisplayName: AgentDisplayName(name), OwnerUserID: ids.UserID,
		},
	}, nil
}

// NormalizeEmail is how emails are compared and stored: trimmed and lowercase.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// AllowList says who may sign in (ADR-0011): people whose email domain or Google Workspace domain is in Domains,
// and people whose email is in Emails. With both empty, everyone may.
type AllowList struct {
	Domains []string // e.g. acme.test
	Emails  []string // e.g. anna@acme.test
}

// Admit returns nil if the identity may sign in. Dev login is never restricted: it has no real authentication, so
// anyone who can reach a dev-mode hub can sign in as anyone anyway.
func (a AllowList) Admit(id ProviderIdentity) error {
	if id.Provider == ProviderDev || (len(a.Domains) == 0 && len(a.Emails) == 0) {
		return nil
	}
	email := NormalizeEmail(id.Email)
	_, emailDomain, _ := strings.Cut(email, "@")
	hd := strings.ToLower(strings.TrimSpace(id.HostedDomain))
	for _, d := range a.Domains {
		if d = strings.ToLower(strings.TrimSpace(d)); d != "" && (d == emailDomain || d == hd) {
			return nil
		}
	}
	for _, e := range a.Emails {
		if NormalizeEmail(e) == email {
			return nil
		}
	}
	hint := "Ask an admin of this hub to add your email address to its allow-list."
	if len(a.Domains) > 0 {
		hint = "Sign in with an account from " + strings.Join(a.Domains, " or ") + ", or ask an admin of this hub to add your email address to its allow-list."
	}
	return kernel.Forbidden("sign_in_not_allowed", email+" may not sign in to this hub", hint)
}

var nonHandle = regexp.MustCompile(`[^a-z0-9-]+`)

// reserved handles would make mentions ambiguous.
var reserved = map[string]bool{"agent": true, "admin": true, "system": true, "hub": true, "everyone": true, "here": true, "channel": true}

const maxHandle = 32

// PreferredHandle is the handle a person would get if it's free: their first name from the display
// name ("Martijn Spitter" → martijn), else the email's local part (bob.smith@… → bob-smith).
func PreferredHandle(id ProviderIdentity) string {
	if fields := strings.Fields(id.DisplayName); len(fields) > 0 {
		if h := BaseHandle(fields[0]); !strings.HasPrefix(h, "user") || strings.HasPrefix(strings.ToLower(fields[0]), "user") {
			return h
		}
	}
	local, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(id.Email)), "@")
	return BaseHandle(local)
}

// BaseHandle turns a name or email local part into a handle candidate: lowercase letters, digits and dashes.
func BaseHandle(local string) string {
	h := strings.ToLower(local)
	h = strings.Map(func(r rune) rune {
		if r == '.' || r == '_' || r == '+' || unicode.IsSpace(r) {
			return '-'
		}
		return r
	}, h)
	h = nonHandle.ReplaceAllString(h, "")
	h = strings.Trim(regexp.MustCompile(`-+`).ReplaceAllString(h, "-"), "-")
	if len(h) > maxHandle {
		h = strings.TrimRight(h[:maxHandle], "-")
	}
	if h == "" || (h[0] >= '0' && h[0] <= '9') {
		h = "user-" + h
	}
	return strings.TrimRight(h, "-")
}

// PickHandle returns base, or base-2, base-3, … whichever is free and not reserved.
func PickHandle(base string, taken map[string]bool) string {
	if !taken[base] && !reserved[base] {
		return base
	}
	for n := 2; ; n++ {
		suffix := "-" + strconv.Itoa(n)
		stem := base
		if len(stem)+len(suffix) > maxHandle {
			stem = strings.TrimRight(stem[:maxHandle-len(suffix)], "-")
		}
		if c := stem + suffix; !taken[c] {
			return c
		}
	}
}

// AgentHandle is the handle of a person's personal agent (ADR-0005), e.g. "anna/agent".
func AgentHandle(userHandle string) string { return userHandle + "/agent" }

// AgentDisplayName is how a personal agent is shown, e.g. "Anna's agent".
func AgentDisplayName(owner string) string {
	if strings.HasSuffix(owner, "s") {
		return owner + "' agent"
	}
	return owner + "'s agent"
}
