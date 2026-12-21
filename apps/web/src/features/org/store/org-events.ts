export const ORG_NAMED = "org.named";
export const ORG_ALLOW_LIST_CHANGED = "org.allow_list_changed";

/** The event types the org feature projects; the event stream adapter subscribes to them. */
export const orgEventTypes = [ORG_NAMED, ORG_ALLOW_LIST_CHANGED] as const;
