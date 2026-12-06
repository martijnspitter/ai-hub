/**
 * The event types that can change a thread's overview (#390): a message posted (a reply, or a link card), a card
 * updated in place, the agents' state, and every ask, handoff and task event. Only some name the thread
 * (`payload.thread_id`); an event that doesn't counts as a change for every thread being watched.
 */
export const threadOverviewEventTypes = [
	"message.posted",
	"message.card_updated",
	"thread.agent_activity_changed",
	"thread.closed",
	"thread.reopened",
	"ask.created",
	"ask.answered",
	"ask.expired",
	"ask.cancelled",
	"handoff.requested",
	"handoff.accepted",
	"handoff.declined",
	"handoff.working",
	"handoff.finished",
	"task.created",
	"task.claimed",
	"task.released",
	"task.lease_expired",
	"task.completed",
	"task.failed",
	"task.cancelled",
	"task.held",
	"task.resumed",
	"task.moved",
] as const;

export const overviewRelevantTypes: ReadonlySet<string> = new Set(threadOverviewEventTypes);
