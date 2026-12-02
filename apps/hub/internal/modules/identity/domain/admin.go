package domain

import "github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"

// People management (#97): admins deactivate and reactivate people, make or remove admins, and revoke people's
// tokens. A hub always keeps at least one active admin.

// UserDeactivated records that an admin deactivated a person: they can't sign in, and their personal agent is
// inactive (it gets no inbox items). Their messages stay.
type UserDeactivated struct {
	UserID string `json:"user_id"`
}

// EventType implements kernel.Event.
func (UserDeactivated) EventType() string { return TypeUserDeactivated }

// UserReactivated records that an admin let a deactivated person sign in again. Their revoked tokens stay revoked.
type UserReactivated struct {
	UserID string `json:"user_id"`
}

// EventType implements kernel.Event.
func (UserReactivated) EventType() string { return TypeUserReactivated }

// UserRoleChanged records that an admin made a person an admin or a member.
type UserRoleChanged struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

// EventType implements kernel.Event.
func (UserRoleChanged) EventType() string { return TypeUserRoleChanged }

// TokensRevoked records that tokens of a person (person and agent tokens) were revoked by an admin, or because the
// person was deactivated. It names the tokens, so replaying it never touches tokens issued later.
type TokensRevoked struct {
	UserID   string   `json:"user_id"`
	TokenIDs []string `json:"token_ids"`
}

// EventType implements kernel.Event.
func (TokensRevoked) EventType() string { return TypeTokensRevoked }

// Person is what people-management decisions need to know about a person and the hub.
type Person struct {
	Exists          bool
	ID              string
	Role            string
	Deactivated     bool
	ActiveAdmins    int      // active admins of the hub, this person included if they are one
	UnrevokedTokens []string // ids of the person's tokens that aren't revoked yet (person and agent tokens)
	ActiveRunners   []Runner // the person's agent's runners that aren't revoked yet (#11)
}

func (p Person) activeAdmin() bool { return !p.Deactivated && p.Role == RoleAdmin }

// Errors of people management.
var (
	ErrUserNotFound = kernel.NotFound("user_not_found", "no person with this id or handle",
		"List people with `hub admin users` (GET /v1/users).")
	ErrLastAdmin = kernel.Conflict("last_admin", "this person is the hub's only active admin",
		"Make someone else an admin first (`hub admin role <handle> admin`): a hub always keeps at least one active admin.")
	ErrInvalidRole = kernel.Invalid("invalid_role", "the role must be admin or member",
		"Use admin or member.")
	ErrUserDeactivated = kernel.Forbidden("user_deactivated", "this account is deactivated on this hub",
		"Ask an admin of this hub to reactivate you.")
)

// Deactivate deactivates a person and revokes all their credentials: tokens and their agent's runners. Deactivating
// a deactivated person changes nothing; the last active admin can't be deactivated, not even by themselves.
func Deactivate(p Person) ([]kernel.Event, error) {
	if !p.Exists {
		return nil, ErrUserNotFound
	}
	if p.Deactivated {
		return nil, nil
	}
	if p.activeAdmin() && p.ActiveAdmins <= 1 {
		return nil, ErrLastAdmin
	}
	return append([]kernel.Event{UserDeactivated{UserID: p.ID}}, credentialsRevoked(p)...), nil
}

// Reactivate lets a deactivated person sign in again. Reactivating an active person changes nothing.
func Reactivate(p Person) ([]kernel.Event, error) {
	if !p.Exists {
		return nil, ErrUserNotFound
	}
	if !p.Deactivated {
		return nil, nil
	}
	return []kernel.Event{UserReactivated{UserID: p.ID}}, nil
}

// ChangeRole makes a person an admin or a member. Giving a person the role they have changes nothing; the last
// active admin can't become a member, not even by their own hand.
func ChangeRole(p Person, role string) ([]kernel.Event, error) {
	if role != RoleAdmin && role != RoleMember {
		return nil, ErrInvalidRole
	}
	if !p.Exists {
		return nil, ErrUserNotFound
	}
	if p.Role == role {
		return nil, nil
	}
	if role == RoleMember && p.activeAdmin() && p.ActiveAdmins <= 1 {
		return nil, ErrLastAdmin
	}
	return []kernel.Event{UserRoleChanged{UserID: p.ID, Role: role}}, nil
}

// RevokeTokens revokes the given tokens of a person, which the caller checked are theirs and not revoked yet. With none
// left to revoke it changes nothing.
func RevokeTokens(p Person, tokenIDs []string) ([]kernel.Event, error) {
	if !p.Exists {
		return nil, ErrUserNotFound
	}
	if len(tokenIDs) == 0 {
		return nil, nil
	}
	return []kernel.Event{TokensRevoked{UserID: p.ID, TokenIDs: tokenIDs}}, nil
}

// RevokeCredentials revokes all of a person's credentials: their tokens (person and agent tokens) and their agent's
// runners, so nothing can get new tokens either. With none left to revoke it changes nothing.
func RevokeCredentials(p Person) ([]kernel.Event, error) {
	if !p.Exists {
		return nil, ErrUserNotFound
	}
	return credentialsRevoked(p), nil
}

func credentialsRevoked(p Person) []kernel.Event {
	var out []kernel.Event
	if len(p.UnrevokedTokens) > 0 {
		out = append(out, TokensRevoked{UserID: p.ID, TokenIDs: p.UnrevokedTokens})
	}
	for _, r := range p.ActiveRunners {
		out = append(out, RunnerRevoked{RunnerID: r.ID, AgentID: r.AgentID})
	}
	return out
}
