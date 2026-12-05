/**
 * The event types that change what the overview shows: sessions, swarms, claimed tasks, asks, handoffs, a thread closed, reopened or archived (an archived thread is gone from the overview, #287), and a message edited or a card
 * updated in place (the thread's status card). Their payloads name people only by id, so any of them counts as a
 * change and the overview reads the work again.
 */
export const workEventTypes = [
	"thread_session.started",
	"thread_session.held",
	"thread_session.released",
	"thread_session.stop_requested",
	"swarm.started",
	"swarm.sub_agent_added",
	"swarm.sub_agent_started",
	"swarm.sub_agent_stop_requested",
	"swarm.sub_agent_finished",
	"swarm.stopped",
	"task.claimed",
	"task.released",
	"task.lease_expired",
	"task.completed",
	"task.failed",
	"task.cancelled",
	"ask.created",
	"ask.answered",
	"ask.expired",
	"ask.cancelled",
	"handoff.requested",
	"handoff.accepted",
	"handoff.declined",
	"handoff.working",
	"handoff.finished",
	"thread.closed",
	"thread.reopened",
	"thread.archived",
	"thread.unarchived",
	"message.edited",
	"message.card_updated",
] as const;
