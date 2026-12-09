package domain

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func applyNamed(p Profile, e kernel.Event) Profile {
	if ev, ok := e.(AgentProfileUpdated); ok {
		p.Description, p.Expertise, p.Tags, p.PreferredRepo = ev.Description, ev.Expertise, ev.Tags, ev.PreferredRepo
		if ev.DisplayName != "" {
			p.CustomName = ev.Name
		}
	}
	return p
}

func named(taken ...string) Profile {
	t := map[string]bool{}
	for _, n := range taken {
		t[FoldName(n)] = true
	}
	return Profile{Owner: NameContext{OwnerName: "Anna de Vries", Taken: t}}
}

func rename(name string) func(Profile) ([]kernel.Event, error) {
	return func(p Profile) ([]kernel.Event, error) {
		return UpdateProfile("agt_anna", p, ProfileChange{Name: &name})
	}
}

func TestTheOwnerNamesTheAgent(t *testing.T) {
	kerneltest.Given(t, named("Bob", "bob", "bob/agent"), applyNamed).When(rename("  Ziggy ")).Then(
		AgentProfileUpdated{AgentID: "agt_anna", Tags: []string{}, DisplayName: "Ziggy", Name: "Ziggy", MentionName: "ziggy"})
}

func TestARenameCarriesWhatMentionsTheAgent(t *testing.T) {
	kerneltest.Given(t, named("Bob", "bob", "bob/agent"), applyNamed).When(rename("Zíggy  Bot")).Then(
		AgentProfileUpdated{AgentID: "agt_anna", Tags: []string{}, DisplayName: "Zíggy  Bot", Name: "Zíggy  Bot", MentionName: "ziggy-bot"})
}

func TestNamesThatCollideAreRefused(t *testing.T) {
	p := named("Bob Jansen", "bob", "Ziggy", "bob/agent", "Zoë")
	for _, name := range []string{"bob jansen", "BOB", "ziggy", "  ZIGGY  ", "Bob/Agent", "zoe", "Zoe\u0308", "Bob   Jansen"} {
		kerneltest.Given(t, p, applyNamed).When(rename(name)).ThenError("name_taken")
	}
}

func TestNameValidation(t *testing.T) {
	kerneltest.Given(t, named(), applyNamed).When(rename(strings.Repeat("x", 81))).ThenError("invalid_name")
	kerneltest.Given(t, named(), applyNamed).When(rename("Zig\x1b[31mgy")).ThenError("invalid_name")
}

func TestAnEmptyNameRestoresTheDerivedOne(t *testing.T) {
	first := AgentProfileUpdated{AgentID: "agt_anna", DisplayName: "Ziggy", Name: "Ziggy"}
	kerneltest.Given(t, named(), applyNamed, first).When(rename("")).Then(
		AgentProfileUpdated{AgentID: "agt_anna", Tags: []string{}, DisplayName: "Anna de Vries' agent"})
	kerneltest.Given(t, named(), applyNamed).When(rename("")).ThenNothing()
	kerneltest.Given(t, named(), applyNamed, first).When(rename("Ziggy")).ThenNothing()
}

func TestAProfileChangeWithoutNameLeavesTheNameAlone(t *testing.T) {
	first := AgentProfileUpdated{AgentID: "agt_anna", DisplayName: "Ziggy", Name: "Ziggy"}
	desc := "Backend"
	kerneltest.Given(t, named(), applyNamed, first).When(func(p Profile) ([]kernel.Event, error) {
		return UpdateProfile("agt_anna", p, ProfileChange{Description: &desc})
	}).Then(AgentProfileUpdated{AgentID: "agt_anna", Description: "Backend", Tags: []string{}, Name: "Ziggy"})
}

func TestSetUserName(t *testing.T) {
	set := func(name string) func(string) ([]kernel.Event, error) {
		return func(current string) ([]kernel.Event, error) { return SetUserName("usr_anna", current, name) }
	}
	apply := func(cur string, e kernel.Event) string {
		if ev, ok := e.(UserProfileUpdated); ok {
			return ev.DisplayName
		}
		return cur
	}
	kerneltest.Given(t, "Anna", apply).When(set(" Anna de Vries ")).Then(UserProfileUpdated{UserID: "usr_anna", DisplayName: "Anna de Vries"})
	kerneltest.Given(t, "Anna", apply).When(set("Anna")).ThenNothing()
	kerneltest.Given(t, "Anna", apply).When(set("  ")).ThenError("invalid_name")
	kerneltest.Given(t, "Anna", apply).When(set(strings.Repeat("é", 81))).ThenError("invalid_name")
	kerneltest.Given(t, "Anna", apply).When(set(strings.Repeat("é", 80))).Then(UserProfileUpdated{UserID: "usr_anna", DisplayName: strings.Repeat("é", 80)})
}

func TestSignInNeverRenamesAPersonWhoAlreadyJoined(t *testing.T) {
	// A returning sign-in (Google's name may differ from the one changed in the hub) records nothing.
	id := ProviderIdentity{Provider: ProviderGoogle, Subject: "g1", Email: "anna@acme.test", EmailVerified: true, DisplayName: "Anna Google"}
	events, err := Join(JoinState{AlreadyJoined: true}, id, NewIDs{})
	if err != nil || len(events) != 0 {
		t.Fatalf("Join of a returning person = %v, %v; want nothing", events, err)
	}
}

func TestMentionName(t *testing.T) {
	for name, want := range map[string]string{
		"Alfred":                "alfred",
		"ALFRED":                "alfred",
		"  Zoë   Bot  ":         "zoe-bot",
		"Zoe\u0308":             "zoe",
		"Ziggy 🤖":               "ziggy",
		"Mr. Robot (v2)":        "mr-robot-v2",
		"Anna - B":              "anna-b",
		"-dash-":                "dash",
		"Ørsted Łukasz":         "orsted-lukasz",
		"🤖":                     "",
		"   ":                   "",
		"日本語":                   "",
		"!!!":                   "",
		strings.Repeat("a", 60): strings.Repeat("a", MaxMentionNameLen),
	} {
		if got := MentionName(name); got != want {
			t.Errorf("MentionName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestANameWhoseMentionNameIsTakenIsRefused(t *testing.T) {
	// Bob's handle is "anna-smith"; another agent is called "Zoe Bot" (mention name zoe-bot).
	p := named("Bob", "anna-smith", "zoe-bot")
	for _, name := range []string{"Anna Smith", "ANNA  SMITH", "Zoë-Bot"} {
		kerneltest.Given(t, p, applyNamed).When(rename(name)).ThenError("name_taken")
	}
}
