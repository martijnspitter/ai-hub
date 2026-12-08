import { AGENT_PROFILE_UPDATED } from "@/core/store/name-changes";

export { AGENT_PROFILE_UPDATED };

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const profilesEventTypes = [AGENT_PROFILE_UPDATED] as const;
