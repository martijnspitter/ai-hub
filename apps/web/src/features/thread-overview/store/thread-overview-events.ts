/**
 * The event types that can change a thread's overview (#390): a message posted (a reply, or a link card), a card
 * updated in place, the agents' state, an agent's update of the Overview, an artifact (the diff of a commit the hub opened
 * brings its title, #850), and every ask and handoff event. Only some name the thread
 * (`payload.thread_id`); an event that doesn't counts as a change for every thread being watched.
 */
export const threadOverviewEventTypes = [
	"message.posted",
	"message.card_updated",
	"thread.agent_activity_changed",
	"thread.closed",
	"thread.reopened",
	"thread.overview_updated",
	"artifact.posted",
	"ask.created",
	"ask.answered",
	"ask.expired",
	"ask.cancelled",
	"handoff.requested",
	"handoff.accepted",
	"handoff.declined",
	"handoff.working",
	"handoff.finished",
] as const;

export const overviewRelevantTypes: ReadonlySet<string> = new Set(threadOverviewEventTypes);
