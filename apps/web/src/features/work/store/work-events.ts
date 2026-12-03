/**
 * The event types that change what the overview shows: sessions, asks, handoffs, and a message edited or a card
 * updated in place (the thread's status card). Their payloads name people only by id, so any of them counts as a
 * change and the overview reads the work again.
 */
export const workEventTypes = [
	"thread_session.started",
	"thread_session.held",
	"thread_session.released",
	"ask.created",
	"ask.answered",
	"ask.expired",
	"ask.cancelled",
	"handoff.requested",
	"handoff.accepted",
	"handoff.declined",
	"handoff.working",
	"handoff.finished",
	"message.edited",
	"message.card_updated",
] as const;
