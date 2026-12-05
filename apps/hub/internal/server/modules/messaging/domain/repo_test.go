package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

const webApp = "github.com/acme/web-app"

func TestCreateChannelMayHaveARepo(t *testing.T) {
	create := func(repo string) func(Channel) ([]kernel.Event, error) {
		return func(Channel) ([]kernel.Event, error) { return CreateChannel(false, dev, "dev", "", repo, anna) }
	}
	kerneltest.Given(t, Channel{}, apply).When(create(" "+webApp+" ")).Then(
		ChannelCreated{SpaceID: dev, Name: "dev", CreatedBy: anna, Repo: webApp}, MemberJoined{SpaceID: dev, ActorID: anna})
	for _, bad := range []string{"/Users/anna/src/web-app", "https://github.com/acme/web-app", "git@github.com:acme/web-app.git"} {
		kerneltest.Given(t, Channel{}, apply).When(create(bad)).ThenError("invalid_repo")
	}
}

func TestAnyMemberSetsAndClearsTheChannelRepo(t *testing.T) {
	joined := MemberJoined{SpaceID: dev, ActorID: agent}
	set := func(repo string) func(Channel) ([]kernel.Event, error) {
		return func(c Channel) ([]kernel.Event, error) { return SetChannelRepo(c, agent, repo) }
	}
	kerneltest.Given(t, Channel{}, apply, created, joined).When(set(webApp)).Then(ChannelRepoSet{SpaceID: dev, Repo: webApp, SetBy: agent})
	// A member who didn't create the channel may change it; setting what it is records nothing; "" clears it.
	withRepo := ChannelCreated{SpaceID: dev, Name: "dev", CreatedBy: anna, Repo: webApp}
	kerneltest.Given(t, Channel{}, apply, withRepo, joined).When(set("github.com/acme/api")).Then(ChannelRepoSet{SpaceID: dev, Repo: "github.com/acme/api", SetBy: agent})
	kerneltest.Given(t, Channel{}, apply, withRepo, joined).When(set(webApp)).ThenNothing()
	kerneltest.Given(t, Channel{}, apply, withRepo, joined).When(set("")).Then(ChannelRepoSet{SpaceID: dev, SetBy: agent})
	kerneltest.Given(t, Channel{}, apply, created, joined).When(set("")).ThenNothing()
}

func TestOnlyMembersChangeTheChannelRepo(t *testing.T) {
	set := func(c Channel) ([]kernel.Event, error) { return SetChannelRepo(c, agent, webApp) }
	kerneltest.Given(t, Channel{}, apply, created).When(set).ThenError("not_channel_member")
	kerneltest.Given(t, Channel{}, apply).When(set).ThenError("channel_not_found")
	kerneltest.Given(t, Channel{}, apply, created, MemberJoined{SpaceID: dev, ActorID: agent}).When(func(c Channel) ([]kernel.Event, error) {
		return SetChannelRepo(c, agent, "web-app")
	}).ThenError("invalid_repo")
}

func TestAThreadsRepoIsSetOnItsFirstMessageOnly(t *testing.T) {
	root := MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: dev, AuthorID: agent, Body: "hi"}
	reply := MessagePosted{MessageID: "msg_2", ThreadID: "msg_1", SpaceID: dev, AuthorID: agent, Body: "re"}
	got, err := StartedIn([]kernel.Event{MemberJoined{SpaceID: dev, ActorID: agent}, root}, "msg_1", webApp)
	if err != nil {
		t.Fatal(err)
	}
	if got[1].(MessagePosted).Repo != webApp {
		t.Fatalf("root has no repo: %+v", got)
	}
	got, _ = StartedIn([]kernel.Event{reply}, "msg_2", webApp)
	if got[0].(MessagePosted).Repo != "" {
		t.Fatalf("a reply got a repo: %+v", got)
	}
	if _, err := StartedIn([]kernel.Event{root}, "msg_1", "/src/web-app"); err == nil {
		t.Fatal("a local path was accepted")
	}
}
