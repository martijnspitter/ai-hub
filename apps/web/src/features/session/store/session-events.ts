import { USER_PROFILE_UPDATED } from "@/core/store/name-changes";

/** The event types this feature projects (`user.profile_updated`: your own name); the event stream adapter subscribes to them. */
export const sessionEventTypes = [USER_PROFILE_UPDATED] as const;
