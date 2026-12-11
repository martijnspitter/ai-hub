export const USER_JOINED = "user.joined";
export const USER_ROLE_CHANGED = "user.role_changed";
export const USER_DEACTIVATED = "user.deactivated";
export const USER_REACTIVATED = "user.reactivated";

/** The event types the members feature projects; the event stream adapter subscribes to them. */
export const memberEventTypes = [
	USER_JOINED,
	USER_ROLE_CHANGED,
	USER_DEACTIVATED,
	USER_REACTIVATED,
] as const;
