/** Your own star on a channel or a direct conversation changed (#654); the hub sends it to your own unit only. */
export const SPACE_STAR_SET = "space.star_set";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const starsEventTypes = [SPACE_STAR_SET] as const;
