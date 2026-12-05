/**
 * The event types that change what your agent used: a reported turn, and the release of the session it ran in (the
 * daemon reports before it releases, so this one also reaches a browser whose stream carries no usage events). Neither
 * is read for its payload: the hub sums the usage, so a change makes the views read it again.
 */
export const usageEventTypes = [
	"thread_session.usage_reported",
	"thread_session.released",
] as const;
