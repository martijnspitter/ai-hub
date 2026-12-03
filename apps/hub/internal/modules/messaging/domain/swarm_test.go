package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel/kerneltest"
)

func applySwarmChannel(c SwarmChannel, e kernel.Event) SwarmChannel {
	switch ev := e.(type) {
	case SwarmChannelOpened:
		c = SwarmChannel{Exists: true, ID: ev.SpaceID, AgentID: ev.AgentID}
	case SwarmChannelArchived:
		c.Archived = true
	}
	return c
}

var swarmOpened = SwarmChannelOpened{SpaceID: "spc_1", AgentID: "agt_anna", Title: "Migrate tests"}

func TestOnlyTheSwarmWritesInASwarmChannelAndItsUnitReadsIt(t *testing.T) {
	annasUnit := []string{"usr_anna", "agt_anna"}
	post := func(unit []string, actor string) func(SwarmChannel) ([]kernel.Event, error) {
		return func(c SwarmChannel) ([]kernel.Event, error) {
			return PostSwarm(c, unit, actor, "msg_1", " hi ", nil, 0)
		}
	}
	kerneltest.Given(t, SwarmChannel{}, applySwarmChannel, swarmOpened).When(post(annasUnit, "agt_anna")).
		Then(MessagePosted{MessageID: "msg_1", ThreadID: "msg_1", SpaceID: "spc_1", AuthorID: "agt_anna", Body: "hi"})
	kerneltest.Given(t, SwarmChannel{}, applySwarmChannel, swarmOpened).When(post(annasUnit, "usr_anna")).ThenError(ErrSwarmReadOnly.Code)
	kerneltest.Given(t, SwarmChannel{}, applySwarmChannel, swarmOpened).When(post([]string{"usr_bob", "agt_bob"}, "agt_bob")).ThenError(ErrSwarmChannelNotFound.Code)
	kerneltest.Given(t, SwarmChannel{}, applySwarmChannel, swarmOpened, SwarmChannelArchived{SpaceID: "spc_1"}).When(post(annasUnit, "agt_anna")).ThenError(ErrSwarmArchived.Code)
}

func TestReplyingInAnUnseenSwarmThreadIsAMissingThread(t *testing.T) {
	kerneltest.Given(t, SwarmChannel{}, applySwarmChannel, swarmOpened).When(func(c SwarmChannel) ([]kernel.Event, error) {
		return ReplySwarm(c, []string{"usr_bob", "agt_bob"}, "msg_1", "agt_bob", "msg_2", "hi", nil, 0)
	}).ThenError(ErrThreadNotFound.Code)
}

func TestArchivingASwarmChannelIsForItsUnitAndRepeatable(t *testing.T) {
	archive := func(unit []string) func(SwarmChannel) ([]kernel.Event, error) {
		return func(c SwarmChannel) ([]kernel.Event, error) { return ArchiveSwarmChannel(c, unit) }
	}
	annasUnit := []string{"usr_anna", "agt_anna"}
	kerneltest.Given(t, SwarmChannel{}, applySwarmChannel, swarmOpened).When(archive(annasUnit)).Then(SwarmChannelArchived{SpaceID: "spc_1"})
	kerneltest.Given(t, SwarmChannel{}, applySwarmChannel, swarmOpened, SwarmChannelArchived{SpaceID: "spc_1"}).When(archive(annasUnit)).ThenNothing()
	kerneltest.Given(t, SwarmChannel{}, applySwarmChannel, swarmOpened).When(archive([]string{"agt_bob"})).ThenError(ErrSwarmChannelNotFound.Code)
}
