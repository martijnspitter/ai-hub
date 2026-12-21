package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func applyOrg(o Org, e kernel.Event) Org {
	switch ev := e.(type) {
	case OrgNamed:
		o.Name = ev.Name
	case OrgAllowListChanged:
		o.Domains, o.Emails = ev.Domains, ev.Emails
	}
	return o
}

func setOrg(c OrgChange, ctx OrgContext) func(Org) ([]kernel.Event, error) {
	return func(o Org) ([]kernel.Event, error) { return SetOrg(o, c, ctx) }
}

func strs(s ...string) *[]string { return &s }
func str(s string) *string       { return &s }

var asAnna = OrgContext{ActorEmail: "anna@acme.test"}

func TestSetOrgNamesTheOrg(t *testing.T) {
	kerneltest.Given(t, Org{}, applyOrg).When(setOrg(OrgChange{Name: str("  Acme ")}, asAnna)).Then(OrgNamed{Name: "Acme"})
}

func TestSetOrgWithUnchangedValuesRecordsNothing(t *testing.T) {
	named := OrgNamed{Name: "Acme"}
	listed := OrgAllowListChanged{Domains: []string{"acme.test"}, Emails: []string{"bob@x.test"}}
	kerneltest.Given(t, Org{}, applyOrg, named, listed).When(setOrg(OrgChange{Name: str("Acme")}, asAnna)).ThenNothing()
	// The same list in another order, case and with an @ is the same list.
	kerneltest.Given(t, Org{}, applyOrg, named, listed).When(setOrg(OrgChange{Domains: strs("@ACME.test", "acme.test"), Emails: strs("Bob@x.test")}, asAnna)).ThenNothing()
	kerneltest.Given(t, Org{}, applyOrg).When(setOrg(OrgChange{}, asAnna)).ThenNothing()
}

func TestSetOrgChangesTheAllowListAndRemembersTheBefore(t *testing.T) {
	listed := OrgAllowListChanged{Domains: []string{"acme.test"}}
	kerneltest.Given(t, Org{}, applyOrg, listed).When(setOrg(OrgChange{Emails: strs(" Bob@Other.test ")}, asAnna)).Then(OrgAllowListChanged{
		Domains: []string{"acme.test"}, Emails: []string{"bob@other.test"}, BeforeDomains: []string{"acme.test"}, BeforeEmails: []string{},
	})
}

func TestSetOrgNameAndListTogether(t *testing.T) {
	kerneltest.Given(t, Org{}, applyOrg).When(setOrg(OrgChange{Name: str("Acme"), Domains: strs("acme.test")}, asAnna)).Then(
		OrgNamed{Name: "Acme"},
		OrgAllowListChanged{Domains: []string{"acme.test"}, Emails: []string{}, BeforeDomains: []string{}, BeforeEmails: []string{}},
	)
}

func TestSetOrgRefusesAnEmptyListOutsideDev(t *testing.T) {
	listed := OrgAllowListChanged{Domains: []string{"acme.test"}}
	kerneltest.Given(t, Org{}, applyOrg, listed).When(setOrg(OrgChange{Domains: strs()}, asAnna)).ThenError("allow_list_empty")
	dev := OrgContext{Dev: true, ActorEmail: "anna@acme.test"}
	kerneltest.Given(t, Org{}, applyOrg, listed).When(setOrg(OrgChange{Domains: strs()}, dev)).Then(
		OrgAllowListChanged{Domains: []string{}, Emails: []string{}, BeforeDomains: []string{"acme.test"}, BeforeEmails: []string{}})
}

func TestSetOrgRefusesToLockTheActingAdminOut(t *testing.T) {
	listed := OrgAllowListChanged{Domains: []string{"acme.test"}}
	kerneltest.Given(t, Org{}, applyOrg, listed).When(setOrg(OrgChange{Domains: strs("other.test")}, asAnna)).ThenError("allow_list_locks_you_out")
	// Removing others is fine, and so is a list that admits the admin by email.
	kerneltest.Given(t, Org{}, applyOrg, OrgAllowListChanged{Domains: []string{"acme.test"}, Emails: []string{"bob@x.test", "anna@acme.test"}}).
		When(setOrg(OrgChange{Domains: strs(), Emails: strs("anna@acme.test")}, asAnna)).
		Then(OrgAllowListChanged{Domains: []string{}, Emails: []string{"anna@acme.test"}, BeforeDomains: []string{"acme.test"}, BeforeEmails: []string{"anna@acme.test", "bob@x.test"}})
}

func TestSetOrgValidates(t *testing.T) {
	kerneltest.Given(t, Org{}, applyOrg).When(setOrg(OrgChange{Name: str("   ")}, asAnna)).ThenError("invalid_org_name")
	kerneltest.Given(t, Org{}, applyOrg).When(setOrg(OrgChange{Name: str("a\nb")}, asAnna)).ThenError("invalid_org_name")
	long := make([]byte, MaxOrgName+1)
	for i := range long {
		long[i] = 'a'
	}
	kerneltest.Given(t, Org{}, applyOrg).When(setOrg(OrgChange{Name: str(string(long))}, asAnna)).ThenError("invalid_org_name")
	kerneltest.Given(t, Org{}, applyOrg).When(setOrg(OrgChange{Domains: strs("nodot")}, asAnna)).ThenError("invalid_allowed_domain")
	kerneltest.Given(t, Org{}, applyOrg).When(setOrg(OrgChange{Emails: strs("not-an-email")}, asAnna)).ThenError("invalid_allowed_email")
}

// #860: the allow-list holds emails only admins may read (ADR-0035 decisions 5, 7, 9). Its event is read under the
// admins' scope whatever scope it was stored with: new events carry it, and events stored before it (scope
// actor:<admin>) follow it, so a replay hides them too.
func TestReadScopeKeepsTheAllowListForAdmins(t *testing.T) {
	for _, stored := range []string{"org", "actor:usr_anna", ScopeAdmins} {
		if got := ReadScope(TypeOrgAllowListChanged, stored); got != ScopeAdmins {
			t.Errorf("ReadScope(allow_list_changed, %q) = %q, want %q", stored, got, ScopeAdmins)
		}
	}
	// Everything else keeps the scope it was stored with: the name is public, and other events are not this rule's.
	for _, tc := range []struct{ typ, scope string }{
		{TypeOrgNamed, "org"}, {TypeUserJoined, "org"}, {TypeTokenIssued, "actor:usr_anna"}, {"message.posted", "space:spc_a"},
	} {
		if got := ReadScope(tc.typ, tc.scope); got != tc.scope {
			t.Errorf("ReadScope(%s, %q) = %q, want it unchanged", tc.typ, tc.scope, got)
		}
	}
}
