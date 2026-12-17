// Public surface of the agent feature: agents' presence and your agent's cockpit (runners, sessions).

export { agentFeature } from "./agent.feature";
export {
	useRunnersRepository,
	useSessionTailRepository,
} from "./repositories/use-cockpit.repository";
export { AgentServiceToken } from "./services/agent.service";
export {
	type SessionTail,
	type SessionTailLookup,
	sessionTailRun,
} from "./services/session-tail.mapper";
export type { ActedNote, Runner } from "./types/agent.types";

export { ActedNoteView } from "./views/acted-note.view";
export { AgentCockpitView } from "./views/agent-cockpit.view";
export { AgentPresenceView } from "./views/agent-presence.view";
export { YourMachinesCardView } from "./views/your-machines-card.view";
