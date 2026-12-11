export const CONNECTION_CREATED = "connection.created";
export const CONNECTION_REVOKED = "connection.revoked";

/** The event types the connections feature projects; the event stream adapter subscribes to them. */
export const connectionEventTypes = [CONNECTION_CREATED, CONNECTION_REVOKED] as const;
