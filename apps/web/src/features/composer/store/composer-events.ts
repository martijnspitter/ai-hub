/** The event types the composer feature projects. */
/** Someone signed in for the first time (apps/hub/internal/server/modules/identity/domain.UserJoined): they can be mentioned. */
export const USER_JOINED = "user.joined";

export const composerEventTypes = [USER_JOINED] as const;
