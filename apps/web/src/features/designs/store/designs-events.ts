export const ARTIFACT_POSTED = "artifact.posted";
export const ARTIFACT_WITHDRAWN = "artifact.withdrawn";

/** The event types the designs slice projects; the event stream adapter subscribes to them. */
export const designsEventTypes = [ARTIFACT_POSTED, ARTIFACT_WITHDRAWN] as const;
