package app_test

import (
	"context"
	"sync"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

func person(u store.User) auth.Actor {
	return auth.Actor{Kind: auth.KindUser, ID: u.ID, UserID: u.ID, Credential: auth.CredentialPerson}
}

func TestDeactivatedPeopleCantSignInAnyWayNorUseATokenIssuedMeanwhile(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	anna, _ := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	bob, _ := svc.SignIn(ctx, dev("bob@acme.test", "Bob"))
	google := domain.ProviderIdentity{Provider: domain.ProviderGoogle, Subject: "g-bob", Email: "bob@acme.test", EmailVerified: true}
	if _, err := svc.SignIn(ctx, google); err != nil {
		t.Fatal(err)
	}
	// Tokens issued around the deactivation (a sign-in racing it) don't work either.
	late, _, err := svc.IssueToken(ctx, bob.ID, "late")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeactivateUser(ctx, person(anna), "", "bob"); err != nil {
		t.Fatal(err)
	}
	later, _, err := svc.IssueToken(ctx, bob.ID, "later")
	if err != nil {
		t.Fatal(err)
	}
	for name, id := range map[string]domain.ProviderIdentity{
		"dev": dev("bob@acme.test", "Bob"), "linked google login": google,
		"new google login": {Provider: domain.ProviderGoogle, Subject: "g-bob-2", Email: "bob@acme.test", EmailVerified: true},
	} {
		if _, err := svc.SignIn(ctx, id); code(err) != "user_deactivated" {
			t.Fatalf("%s sign-in while deactivated: %v", name, err)
		}
	}
	for _, token := range []string{late, later} {
		if _, err := svc.Authenticate(ctx, token, "", "", ""); code(err) != "invalid_token" {
			t.Fatalf("a token of a deactivated person: %v", err)
		}
	}
}

func TestTwoAdminsDemotingEachOtherAtOnceLeaveOne(t *testing.T) {
	ctx := context.Background()
	svc, _ := setup(t)
	anna, _ := svc.SignIn(ctx, dev("anna@acme.test", "Anna"))
	bob, _ := svc.SignIn(ctx, dev("bob@acme.test", "Bob"))
	if _, err := svc.SetUserRole(ctx, person(anna), "", "bob", domain.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	for range 20 {
		var wg sync.WaitGroup
		errs := make([]error, 2)
		wg.Add(2)
		go func() { defer wg.Done(); _, errs[0] = svc.SetUserRole(ctx, person(anna), "", "bob", domain.RoleMember) }()
		go func() { defer wg.Done(); _, errs[1] = svc.DeactivateUser(ctx, person(bob), "", "anna") }()
		wg.Wait()
		admins, _, err := svc.ListUsers(ctx, "", 10)
		if err != nil {
			t.Fatal(err)
		}
		active := 0
		for _, u := range admins {
			if u.Role == domain.RoleAdmin && u.DeactivatedAt == nil {
				active++
			}
		}
		if active != 1 {
			t.Fatalf("%d active admins after demoting and deactivating at once (%v)", active, errs)
		}
		// Back to two admins for the next round.
		var admin store.User
		for _, u := range admins {
			if u.Role == domain.RoleAdmin && u.DeactivatedAt == nil {
				admin = u
			}
		}
		if _, err := svc.ReactivateUser(ctx, person(admin), "", "anna"); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.SetUserRole(ctx, person(admin), "", "bob", domain.RoleAdmin); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.SetUserRole(ctx, person(admin), "", "anna", domain.RoleAdmin); err != nil {
			t.Fatal(err)
		}
	}
}
