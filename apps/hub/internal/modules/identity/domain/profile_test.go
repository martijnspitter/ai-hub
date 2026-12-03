package domain

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel/kerneltest"
)

func applyProfile(p Profile, e kernel.Event) Profile {
	if ev, ok := e.(AgentProfileUpdated); ok {
		p = Profile{Description: ev.Description, Expertise: ev.Expertise, Tags: ev.Tags}
	}
	return p
}

func change(c ProfileChange) func(Profile) ([]kernel.Event, error) {
	return func(p Profile) ([]kernel.Event, error) { return UpdateProfile("agt_anna", p, c) }
}

func ptr[T any](v T) *T { return &v }

func TestUpdateProfileNormalisesAndKeepsWhatIsNotPassed(t *testing.T) {
	kerneltest.Given(t, Profile{}, applyProfile).When(change(ProfileChange{
		Description: ptr("  Backend of acme/api "), Tags: ptr([]string{"Payments", "api", "payments"}),
	})).Then(AgentProfileUpdated{AgentID: "agt_anna", Description: "Backend of acme/api", Tags: []string{"api", "payments"}})

	first := AgentProfileUpdated{AgentID: "agt_anna", Description: "Backend", Expertise: "Payments", Tags: []string{"api"}}
	kerneltest.Given(t, Profile{}, applyProfile, first).When(change(ProfileChange{Expertise: ptr("Postgres")})).Then(
		AgentProfileUpdated{AgentID: "agt_anna", Description: "Backend", Expertise: "Postgres", Tags: []string{"api"}})
}

func TestUpdateProfileWithoutChangeRecordsNothing(t *testing.T) {
	first := AgentProfileUpdated{AgentID: "agt_anna", Description: "Backend", Tags: []string{"api"}}
	kerneltest.Given(t, Profile{}, applyProfile, first).When(change(ProfileChange{Description: ptr("Backend"), Tags: ptr([]string{"API"})})).ThenNothing()
	kerneltest.Given(t, Profile{}, applyProfile).When(change(ProfileChange{})).ThenNothing()
}

func TestUpdateProfileRefusesBadInput(t *testing.T) {
	kerneltest.Given(t, Profile{}, applyProfile).When(change(ProfileChange{Description: ptr("a\x1b[2J")})).ThenError("invalid_description")
	kerneltest.Given(t, Profile{}, applyProfile).When(change(ProfileChange{Description: ptr("a\nb")})).ThenError("invalid_description")
	kerneltest.Given(t, Profile{}, applyProfile).When(change(ProfileChange{Description: ptr(strings.Repeat("x", 281))})).ThenError("invalid_description")
	kerneltest.Given(t, Profile{}, applyProfile).When(change(ProfileChange{Expertise: ptr("x\x07")})).ThenError("invalid_expertise")
	kerneltest.Given(t, Profile{}, applyProfile).When(change(ProfileChange{Expertise: ptr("line one\nline two")})).Then(
		AgentProfileUpdated{AgentID: "agt_anna", Expertise: "line one\nline two", Tags: []string{}})
	kerneltest.Given(t, Profile{}, applyProfile).When(change(ProfileChange{Tags: ptr([]string{"has space"})})).ThenError("invalid_tag")
	many := make([]string, MaxProfileTags+1)
	for i := range many {
		many[i] = "t" + strings.Repeat("a", i)
	}
	kerneltest.Given(t, Profile{}, applyProfile).When(change(ProfileChange{Tags: ptr(many)})).ThenError("invalid_tag")
}
