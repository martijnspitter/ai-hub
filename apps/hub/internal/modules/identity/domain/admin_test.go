package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel/kerneltest"
)

// applyPerson folds people-management events into a person's state.
func applyPerson(p Person, e kernel.Event) Person {
	switch ev := e.(type) {
	case UserJoined:
		p.Exists, p.ID, p.Role = true, ev.UserID, ev.Role
		if ev.Role == RoleAdmin {
			p.ActiveAdmins++
		}
	case UserDeactivated:
		if p.activeAdmin() {
			p.ActiveAdmins--
		}
		p.Deactivated = true
	case UserReactivated:
		p.Deactivated = false
		if p.activeAdmin() {
			p.ActiveAdmins++
		}
	case UserRoleChanged:
		switch {
		case p.activeAdmin() && ev.Role == RoleMember:
			p.ActiveAdmins--
		case !p.Deactivated && p.Role == RoleMember && ev.Role == RoleAdmin:
			p.ActiveAdmins++
		}
		p.Role = ev.Role
	case TokensRevoked:
		p.UnrevokedTokens = nil
	}
	return p
}

var (
	bobJoined  = UserJoined{UserID: "usr_bob", Handle: "bob", Role: RoleMember}
	annaJoined = UserJoined{UserID: "usr_anna", Handle: "anna", Role: RoleAdmin}
)

// with returns a starting state: the hub's other active admins, and the person's working tokens.
func with(otherAdmins int, tokens ...string) Person {
	return Person{ActiveAdmins: otherAdmins, UnrevokedTokens: tokens}
}

func TestDeactivateRevokesEveryTokenOfThePerson(t *testing.T) {
	kerneltest.Given(t, with(1, "tok_cli", "tok_web", "tok_agent"), applyPerson, bobJoined).When(Deactivate).Then(
		UserDeactivated{UserID: "usr_bob"},
		TokensRevoked{UserID: "usr_bob", TokenIDs: []string{"tok_cli", "tok_web", "tok_agent"}},
	)
	kerneltest.Given(t, with(1), applyPerson, bobJoined).When(Deactivate).Then(UserDeactivated{UserID: "usr_bob"})
}

func TestDeactivateIsIdempotentAndReactivateUndoesIt(t *testing.T) {
	deactivated := UserDeactivated{UserID: "usr_bob"}
	kerneltest.Given(t, with(1), applyPerson, bobJoined, deactivated).When(Deactivate).ThenNothing()
	kerneltest.Given(t, with(1), applyPerson, bobJoined, deactivated).When(Reactivate).Then(UserReactivated{UserID: "usr_bob"})
	kerneltest.Given(t, with(1), applyPerson, bobJoined).When(Reactivate).ThenNothing()
	kerneltest.Given(t, with(1), applyPerson, bobJoined, deactivated, UserReactivated{UserID: "usr_bob"}).When(Deactivate).
		Then(deactivated)
}

func TestTheLastActiveAdminStays(t *testing.T) {
	// Anna is the only admin: she can't be deactivated or made a member, not even by herself.
	kerneltest.Given(t, with(0), applyPerson, annaJoined).When(Deactivate).ThenError("last_admin")
	kerneltest.Given(t, with(0), applyPerson, annaJoined).When(changeRole(RoleMember)).ThenError("last_admin")
	// With Bob as a second admin, she can.
	kerneltest.Given(t, with(1), applyPerson, annaJoined).When(Deactivate).Then(UserDeactivated{UserID: "usr_anna"})
	kerneltest.Given(t, with(1), applyPerson, annaJoined).When(changeRole(RoleMember)).
		Then(UserRoleChanged{UserID: "usr_anna", Role: RoleMember})
	// A deactivated admin isn't one of the active admins: demoting them is fine.
	kerneltest.Given(t, with(1), applyPerson, annaJoined, UserDeactivated{UserID: "usr_anna"}).When(changeRole(RoleMember)).
		Then(UserRoleChanged{UserID: "usr_anna", Role: RoleMember})
}

func changeRole(role string) func(Person) ([]kernel.Event, error) {
	return func(p Person) ([]kernel.Event, error) { return ChangeRole(p, role) }
}

func TestChangeRole(t *testing.T) {
	kerneltest.Given(t, with(1), applyPerson, bobJoined).When(changeRole(RoleAdmin)).Then(UserRoleChanged{UserID: "usr_bob", Role: RoleAdmin})
	kerneltest.Given(t, with(1), applyPerson, bobJoined).When(changeRole(RoleMember)).ThenNothing()
	kerneltest.Given(t, with(1), applyPerson, bobJoined).When(changeRole("owner")).ThenError("invalid_role")
}

func TestRevokeTokens(t *testing.T) {
	revoke := func(ids ...string) func(Person) ([]kernel.Event, error) {
		return func(p Person) ([]kernel.Event, error) { return RevokeTokens(p, ids) }
	}
	kerneltest.Given(t, with(1, "tok_cli"), applyPerson, bobJoined).When(revoke("tok_cli")).
		Then(TokensRevoked{UserID: "usr_bob", TokenIDs: []string{"tok_cli"}})
	kerneltest.Given(t, with(1), applyPerson, bobJoined).When(revoke()).ThenNothing()
}

func TestPeopleManagementNeedsAPerson(t *testing.T) {
	for name, decide := range map[string]func(Person) ([]kernel.Event, error){
		"deactivate": Deactivate, "reactivate": Reactivate, "role": changeRole(RoleAdmin),
		"revoke": func(p Person) ([]kernel.Event, error) { return RevokeTokens(p, []string{"tok_1"}) },
	} {
		t.Run(name, func(t *testing.T) {
			kerneltest.Given(t, with(1), applyPerson).When(decide).ThenError("user_not_found")
		})
	}
}

func TestDeactivatedPeopleCantSignIn(t *testing.T) {
	kerneltest.Given(t, JoinState{AlreadyJoined: true, Deactivated: true}, apply).When(join(anna)).ThenError("user_deactivated")
	google := ProviderIdentity{Provider: ProviderGoogle, Subject: "g-1", Email: "anna@acme.test", EmailVerified: true}
	kerneltest.Given(t, JoinState{EmailOwner: "usr_anna", Deactivated: true}, apply).When(join(google)).ThenError("user_deactivated")
}
