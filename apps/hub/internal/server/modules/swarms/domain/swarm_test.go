package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

// applySwarm folds swarm events into a swarm's state.
func applySwarm(s Swarm, e kernel.Event) Swarm {
	switch ev := e.(type) {
	case SwarmStarted:
		s = Swarm{Exists: true, ID: ev.SwarmID, AgentID: ev.AgentID, State: StateWorking, MaxSubAgents: ev.MaxSubAgents, OwnerMax: s.OwnerMax, KeyHash: ev.KeyHash}
	case SubAgentAdded:
		s.SubAgents = append(append([]SubAgent{}, s.SubAgents...), SubAgent{Number: ev.Number, State: SubRequested})
	case SubAgentStarted:
		s.SubAgents = setState(s.SubAgents, ev.Number, SubRunning)
	case SubAgentStopRequested:
		s.SubAgents = setState(s.SubAgents, ev.Number, SubStopping)
	case SubAgentFinished:
		s.SubAgents = setState(s.SubAgents, ev.Number, ev.State)
	case SwarmStopped:
		s.State = StateStopped
	}
	return s
}

func setState(in []SubAgent, number int, state string) []SubAgent {
	out := append([]SubAgent{}, in...)
	for i := range out {
		if out[i].Number == number {
			out[i].State = state
		}
	}
	return out
}

var started = SwarmStarted{SwarmID: "swm_1", AgentID: "agt_anna", Title: "Migrate tests", ChannelID: "spc_1", MaxSubAgents: 2, KeyHash: KeyHash("lead-key")}

// startedUncapped is a swarm without a cap of its own: it follows the owner's setting.
var startedUncapped = SwarmStarted{SwarmID: "swm_1", AgentID: "agt_anna", Title: "Migrate tests", ChannelID: "spc_1", KeyHash: KeyHash("lead-key")}

func added(n int) SubAgentAdded {
	return SubAgentAdded{SwarmID: "swm_1", AgentID: "agt_anna", Number: n, ThreadID: "msg_1", Brief: "Port the tests"}
}

func TestStartSwarmKeepsOnlyACapTheLeadAsked(t *testing.T) {
	start := func(max int) func(Swarm) ([]kernel.Event, error) {
		return func(Swarm) ([]kernel.Event, error) {
			return StartSwarm("swm_1", "agt_anna", "  Migrate tests ", "spc_1", "lead-key", max)
		}
	}
	event := func(max int) SwarmStarted {
		return SwarmStarted{SwarmID: "swm_1", AgentID: "agt_anna", Title: "Migrate tests", ChannelID: "spc_1", MaxSubAgents: max, KeyHash: KeyHash("lead-key")}
	}
	// No cap of its own: the swarm follows the owner's setting (#770). The hub caps nothing.
	kerneltest.Given(t, Swarm{}, applySwarm).When(start(0)).Then(event(0))
	kerneltest.Given(t, Swarm{}, applySwarm).When(start(-3)).Then(event(0))
	kerneltest.Given(t, Swarm{}, applySwarm).When(start(2)).Then(event(2))
	kerneltest.Given(t, Swarm{}, applySwarm).When(start(40)).Then(event(40))
	kerneltest.Given(t, Swarm{}, applySwarm).When(func(Swarm) ([]kernel.Event, error) {
		return StartSwarm("swm_1", "agt_anna", "  ", "spc_1", "lead-key", 0)
	}).ThenError(errTitle.Code)
}

// Without a cap of its own a swarm follows the owner's setting as it is when the sub-agent is added (#770): raising it
// lets a running swarm add more, and the swarm's own cap, when set, stays what it is.
func TestAddSubAgentFollowsTheOwnersSettingLive(t *testing.T) {
	add := func(s Swarm) ([]kernel.Event, error) { return AddSubAgent(s, "lead-key", "msg_1", "Port the tests") }
	with := func(ownerMax int, events ...kernel.Event) *kerneltest.Scenario[Swarm] {
		return kerneltest.Given(t, Swarm{OwnerMax: ownerMax}, applySwarm, events...)
	}
	three := []kernel.Event{startedUncapped, added(1), added(2), added(3)}
	with(3, three...).When(add).ThenError(ErrLimit.Code)
	with(6, three...).When(add).Then(added(4))
	with(6, append(three, added(4), added(5), added(6))...).When(add).ThenError(ErrLimit.Code)
	// Nothing read yet: the default of 4.
	with(0, three...).When(add).Then(added(4))
	// The swarm's own cap wins over the owner's setting, up or down.
	with(6, started, added(1), added(2)).When(add).ThenError(ErrLimit.Code)
	big := SwarmStarted{SwarmID: "swm_1", AgentID: "agt_anna", Title: "Migrate tests", ChannelID: "spc_1", MaxSubAgents: 8, KeyHash: KeyHash("lead-key")}
	with(2, big, added(1), added(2), added(3)).When(add).Then(added(4))
}

func TestAddSubAgentNumbersThemAndHonoursTheLimit(t *testing.T) {
	add := func(s Swarm) ([]kernel.Event, error) { return AddSubAgent(s, "lead-key", "msg_1", " Port the tests ") }
	kerneltest.Given(t, Swarm{}, applySwarm, started).When(add).Then(added(1))
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1)).When(add).Then(added(2))
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1), added(2)).When(add).ThenError(ErrLimit.Code)
	// A sub-agent that ended makes room, and numbers are not reused.
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1), added(2), SubAgentFinished{SwarmID: "swm_1", Number: 1, State: SubDone}).
		When(add).Then(added(3))
	kerneltest.Given(t, Swarm{}, applySwarm, started, SwarmStopped{SwarmID: "swm_1"}).When(add).ThenError(ErrStopped.Code)
	kerneltest.Given(t, Swarm{}, applySwarm).When(add).ThenError(ErrNotFound.Code)
	kerneltest.Given(t, Swarm{}, applySwarm, started).When(func(s Swarm) ([]kernel.Event, error) {
		return AddSubAgent(s, "lead-key", "msg_1", "  ")
	}).ThenError(errBrief.Code)
}

func TestOnlyOneProcessTakesASubAgent(t *testing.T) {
	take := func(s Swarm) ([]kernel.Event, error) { return StartSubAgent(s, 1, "run_1") }
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1)).When(take).Then(SubAgentStarted{SwarmID: "swm_1", AgentID: "agt_anna", Number: 1, RunnerID: "run_1"})
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1), SubAgentStarted{SwarmID: "swm_1", Number: 1}).When(take).ThenError(ErrTaken.Code)
	kerneltest.Given(t, Swarm{}, applySwarm, started).When(take).ThenError(ErrSubAgentNotFound.Code)
}

func TestStoppingASubAgent(t *testing.T) {
	stop := func(s Swarm) ([]kernel.Event, error) { return StopSubAgent(s, 1) }
	// Nobody took it: it ends at once.
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1)).When(stop).Then(SubAgentFinished{SwarmID: "swm_1", AgentID: "agt_anna", Number: 1, State: SubStopped})
	// Running: its runner is asked to stop it.
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1), SubAgentStarted{SwarmID: "swm_1", Number: 1}).When(stop).
		Then(SubAgentStopRequested{SwarmID: "swm_1", AgentID: "agt_anna", Number: 1})
	// Again, or once ended: nothing changes.
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1), SubAgentStarted{SwarmID: "swm_1", Number: 1}, SubAgentStopRequested{SwarmID: "swm_1", Number: 1}).When(stop).ThenNothing()
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1), SubAgentFinished{SwarmID: "swm_1", Number: 1, State: SubDone}).When(stop).ThenNothing()
}

func TestStoppingTheSwarmStopsItsSubAgents(t *testing.T) {
	stop := StopSwarm
	kerneltest.Given(t, Swarm{}, applySwarm, started, added(1), added(2), SubAgentStarted{SwarmID: "swm_1", Number: 2}).When(stop).Then(
		SubAgentFinished{SwarmID: "swm_1", AgentID: "agt_anna", Number: 1, State: SubStopped},
		SubAgentStopRequested{SwarmID: "swm_1", AgentID: "agt_anna", Number: 2},
		SwarmStopped{SwarmID: "swm_1", AgentID: "agt_anna"},
	)
	kerneltest.Given(t, Swarm{}, applySwarm, started, SwarmStopped{SwarmID: "swm_1"}).When(stop).ThenNothing()
}

func TestFinishingASubAgent(t *testing.T) {
	cost, in := 0.4, int64(100)
	finish := func(state string) func(Swarm) ([]kernel.Event, error) {
		return func(s Swarm) ([]kernel.Event, error) { return FinishSubAgent(s, 1, state, "", &cost, &in, nil) }
	}
	running := []kernel.Event{started, added(1), SubAgentStarted{SwarmID: "swm_1", Number: 1}}
	kerneltest.Given(t, Swarm{}, applySwarm, running...).When(finish(SubDone)).
		Then(SubAgentFinished{SwarmID: "swm_1", AgentID: "agt_anna", Number: 1, State: SubDone, CostUSD: &cost, InputTokens: &in})
	kerneltest.Given(t, Swarm{}, applySwarm, running...).When(finish("weird")).ThenError(errFinish.Code)
	kerneltest.Given(t, Swarm{}, applySwarm, append(running, SubAgentFinished{SwarmID: "swm_1", Number: 1, State: SubFailed})...).When(finish(SubDone)).ThenNothing()
}

func TestASwarmNeedsTheOwnersWorkModeKey(t *testing.T) {
	start := func(key string) func(Swarm) ([]kernel.Event, error) {
		return func(Swarm) ([]kernel.Event, error) { return StartSwarm("swm_1", "agt_anna", "Job", "spc_1", key, 0) }
	}
	// Without a key (talk mode, a handoff's work, a sub-agent) nothing starts.
	kerneltest.Given(t, Swarm{}, applySwarm).When(start("")).ThenError(ErrNeedsOwnerWork.Code)

	add := func(key string) func(Swarm) ([]kernel.Event, error) {
		return func(s Swarm) ([]kernel.Event, error) { return AddSubAgent(s, key, "msg_1", "Port the tests") }
	}
	// Only the lead session that started the swarm adds sub-agents: not a sub-agent (no key), not a forged key.
	kerneltest.Given(t, Swarm{}, applySwarm, started).When(add("")).ThenError(ErrNeedsOwnerWork.Code)
	kerneltest.Given(t, Swarm{}, applySwarm, started).When(add("forged")).ThenError(ErrNeedsOwnerWork.Code)
	kerneltest.Given(t, Swarm{}, applySwarm, started).When(add("lead-key")).Then(added(1))
}
