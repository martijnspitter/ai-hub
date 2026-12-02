package domain

import (
	"errors"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel/kerneltest"
)

var ids = NewIDs{UserID: "usr_1", AgentID: "agt_1"}

func apply(s JoinState, _ kernel.Event) JoinState { return s }

func join(id ProviderIdentity) func(JoinState) ([]kernel.Event, error) {
	return func(s JoinState) ([]kernel.Event, error) { return Join(s, id, ids) }
}

var anna = ProviderIdentity{Provider: "dev", Subject: "anna@acme.test", Email: "Anna@Acme.test", EmailVerified: true, DisplayName: "Anna"}

func TestFirstPersonBecomesAdminWithTheirAgent(t *testing.T) {
	kerneltest.Given(t, JoinState{FirstUser: true}, apply).When(join(anna)).Then(
		UserJoined{UserID: "usr_1", Handle: "anna", Email: "anna@acme.test", DisplayName: "Anna", Role: RoleAdmin, Provider: "dev", Subject: "anna@acme.test"},
		AgentRegistered{AgentID: "agt_1", Kind: "personal", Handle: "anna/agent", DisplayName: "Anna's agent", OwnerUserID: "usr_1"},
	)
}

func TestLaterPeopleAreMembersAndGetAFreeHandle(t *testing.T) {
	bob := ProviderIdentity{Provider: "dev", Subject: "s", Email: "bob.smith@acme.test", EmailVerified: true}
	kerneltest.Given(t, JoinState{TakenHandles: map[string]bool{"bob-smith": true, "bob-smith-2": true}}, apply).When(join(bob)).Then(
		UserJoined{UserID: "usr_1", Handle: "bob-smith-3", Email: "bob.smith@acme.test", DisplayName: "bob.smith", Role: RoleMember, Provider: "dev", Subject: "s"},
		AgentRegistered{AgentID: "agt_1", Kind: "personal", Handle: "bob-smith-3/agent", DisplayName: "bob.smith's agent", OwnerUserID: "usr_1"},
	)
}

func TestSigningInAgainChangesNothing(t *testing.T) {
	kerneltest.Given(t, JoinState{AlreadyJoined: true}, apply).When(join(anna)).ThenNothing()
}

func TestRejectsBadOrUnverifiedEmail(t *testing.T) {
	kerneltest.Given(t, JoinState{}, apply).When(join(ProviderIdentity{Email: "not-an-email", EmailVerified: true})).ThenError("invalid_email")
	unverified := ProviderIdentity{Provider: ProviderGoogle, Subject: "g-1", Email: "anna@acme.test"}
	kerneltest.Given(t, JoinState{}, apply).When(join(unverified)).ThenError("email_not_verified")
	kerneltest.Given(t, JoinState{EmailOwner: "usr_anna"}, apply).When(join(unverified)).ThenError("email_not_verified")
}

func TestANewLoginWithAKnownVerifiedEmailLinksToThatPerson(t *testing.T) {
	google := ProviderIdentity{Provider: ProviderGoogle, Subject: "g-1", Email: "Anna@acme.test", EmailVerified: true, DisplayName: "Anna Smith"}
	kerneltest.Given(t, JoinState{EmailOwner: "usr_anna", TakenHandles: map[string]bool{"anna": true}}, apply).When(join(google)).Then(
		LoginLinked{UserID: "usr_anna", Provider: ProviderGoogle, Subject: "g-1", Email: "anna@acme.test"},
	)
}

func TestAllowList(t *testing.T) {
	google := func(email, hd string) ProviderIdentity {
		return ProviderIdentity{Provider: ProviderGoogle, Subject: "g", Email: email, EmailVerified: true, HostedDomain: hd}
	}
	cases := []struct {
		name  string
		list  AllowList
		id    ProviderIdentity
		allow bool
	}{
		{"no lists: everyone", AllowList{}, google("x@any.test", ""), true},
		{"email domain", AllowList{Domains: []string{"Acme.test"}}, google("anna@ACME.test", ""), true},
		{"workspace domain", AllowList{Domains: []string{"acme.test"}}, google("anna@acme-mail.test", "acme.test"), true},
		{"other domain", AllowList{Domains: []string{"acme.test"}}, google("eve@evil.test", ""), false},
		{"subdomain is another domain", AllowList{Domains: []string{"acme.test"}}, google("eve@evil.acme.test", ""), false},
		{"listed email", AllowList{Domains: []string{"acme.test"}, Emails: []string{" Bob@Other.test"}}, google("bob@other.test", ""), true},
		{"unlisted email", AllowList{Emails: []string{"bob@other.test"}}, google("eve@other.test", ""), false},
		{"dev login is not restricted", AllowList{Domains: []string{"acme.test"}}, ProviderIdentity{Provider: ProviderDev, Email: "eve@evil.test"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.list.Admit(tc.id)
			var ke *kernel.Error
			switch {
			case tc.allow && err != nil:
				t.Fatalf("rejected: %v", err)
			case !tc.allow && (!errors.As(err, &ke) || ke.Code != "sign_in_not_allowed" || ke.Hint == ""):
				t.Fatalf("admitted or wrong error: %v", err)
			}
		})
	}
}

func TestBaseHandle(t *testing.T) {
	cases := map[string]string{
		"anna":                                "anna",
		"Anna.Maria_Smith+hub":                "anna-maria-smith-hub",
		"émile":                               "mile",
		"42":                                  "user-42",
		"...":                                 "user",
		"a-very-long-local-part-that-goes-on": "a-very-long-local-part-that-goes",
	}
	for in, want := range cases {
		if got := BaseHandle(in); got != want {
			t.Errorf("BaseHandle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPreferredHandle(t *testing.T) {
	cases := map[ProviderIdentity]string{
		{DisplayName: "Martijn Spitter", Email: "info@spitter.test"}: "martijn",
		{DisplayName: "", Email: "bob.smith@acme.test"}:              "bob-smith",
		{DisplayName: "李雷", Email: "lilei@acme.test"}:                "lilei",
		{DisplayName: "Userbot", Email: "x@acme.test"}:               "userbot",
	}
	for id, want := range cases {
		if got := PreferredHandle(id); got != want {
			t.Errorf("PreferredHandle(%+v) = %q, want %q", id, got, want)
		}
	}
}

func taken(handles ...string) map[string]bool {
	m := map[string]bool{}
	for _, h := range handles {
		m[h] = true
	}
	return m
}

func TestAClashIsMadeUniqueWithLastNameLettersFirst(t *testing.T) {
	martijn := ProviderIdentity{Provider: "dev", Subject: "s", Email: "m@acme.test", EmailVerified: true, DisplayName: "Martijn Spitter"}
	kerneltest.Given(t, JoinState{TakenHandles: taken("martijn")}, apply).When(join(martijn)).Then(
		UserJoined{UserID: "usr_1", Handle: "martijn-s", Email: "m@acme.test", DisplayName: "Martijn Spitter", Role: RoleMember, Provider: "dev", Subject: "s"},
		AgentRegistered{AgentID: "agt_1", Kind: "personal", Handle: "martijn-s/agent", DisplayName: "Martijn Spitter's agent", OwnerUserID: "usr_1"},
	)
}

func TestHandleParts(t *testing.T) {
	cases := []struct {
		id          ProviderIdentity
		first, last string
	}{
		{ProviderIdentity{DisplayName: "Martijn Spitter", Email: "info@spitter.test"}, "martijn", "spitter"},
		{ProviderIdentity{DisplayName: "Anna van der Berg", Email: "a@acme.test"}, "anna", "vanderberg"},
		{ProviderIdentity{DisplayName: "Anna Berg-Smith", Email: "a@acme.test"}, "anna", "bergsmith"},
		{ProviderIdentity{DisplayName: "Bob Müller 2nd", Email: "b@acme.test"}, "bob", "mllernd"},
		{ProviderIdentity{DisplayName: "Anna", Email: "a@acme.test"}, "anna", ""},
		{ProviderIdentity{DisplayName: "", Email: "bob.smith@acme.test"}, "bob-smith", ""},
		{ProviderIdentity{DisplayName: "李雷 韩梅", Email: "lilei@acme.test"}, "lilei", ""},
	}
	for _, tc := range cases {
		if first, last := HandleParts(tc.id); first != tc.first || last != tc.last {
			t.Errorf("HandleParts(%q) = %q, %q, want %q, %q", tc.id.DisplayName, first, last, tc.first, tc.last)
		}
	}
}

func TestPickHandle(t *testing.T) {
	long30 := "abcdefghijklmnopqrstuvwxyzabcd"
	long32 := long30 + "ef"
	cases := []struct {
		name, first, last string
		taken             map[string]bool
		want              string
	}{
		{"free first name", "martijn", "spitter", nil, "martijn"},
		{"clash takes the first last-name letter", "martijn", "spitter", taken("martijn"), "martijn-s"},
		{"clash on -s takes two letters", "martijn", "spitter", taken("martijn", "martijn-s"), "martijn-sp"},
		{
			"full last name taken falls back to numbers", "martijn", "spitter",
			taken("martijn", "martijn-s", "martijn-sp", "martijn-spi", "martijn-spit", "martijn-spitt", "martijn-spitte", "martijn-spitter"), "martijn-2",
		},
		{"numbers skip taken ones", "anna", "b", taken("anna", "anna-b", "anna-2"), "anna-3"},
		{"no last name goes straight to numbers", "anna", "", taken("anna"), "anna-2"},
		{"multi-word last name", "anna", "vanderberg", taken("anna", "anna-v"), "anna-va"},
		{"last-name letters stop at the length limit", long30, "smith", taken(long30, long30+"-s"), long30 + "-2"},
		{"a first name at the limit goes straight to numbers", long32, "smith", taken(long32), long30 + "-2"},
		{"reserved first name", "admin", "smith", nil, "admin-s"},
		{"reserved first name without last name", "admin", "", nil, "admin-2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := PickHandle(tc.first, tc.last, tc.taken)
			if got != tc.want {
				t.Fatalf("PickHandle(%q, %q) = %q, want %q", tc.first, tc.last, got, tc.want)
			}
			if len(got) > maxHandle {
				t.Fatalf("%q is longer than %d", got, maxHandle)
			}
		})
	}
}

func TestAgentDisplayName(t *testing.T) {
	if AgentDisplayName("Anna") != "Anna's agent" || AgentDisplayName("Jesus") != "Jesus' agent" {
		t.Fatal("possessive")
	}
}
