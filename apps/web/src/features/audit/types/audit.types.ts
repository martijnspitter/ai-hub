/** Who did something: the actor of an audited event. */
export interface AuditActor {
	readonly id: string;
	readonly handle: string;
	readonly displayName: string;
}

/** One entry of the admin audit log: an event the hub recorded about who can do what (`list_audit_log`). */
export interface AuditEntry {
	readonly id: string;
	/** The event type, an open set: a newer hub adds kinds this app has never seen. */
	readonly type: string;
	readonly occurredAt: string;
	readonly actor: AuditActor;
	/** The credential the request came with (`person`, `agent`), when the hub says. */
	readonly credential: string | null;
	readonly harness: string | null;
	readonly subject: string;
	/** The event's data as the hub stores it (ids, roles), never a secret. */
	readonly payload: Readonly<Record<string, unknown>>;
}

export interface AuditPage {
	readonly entries: readonly AuditEntry[];
	readonly nextCursor: string | null;
}

export interface AuditEntryViewModel {
	readonly id: string;
	/** The kind in words ("Role changed"); an unknown kind shows as the hub names it. */
	readonly what: string;
	readonly kind: string;
	readonly who: string;
	readonly handle: string;
	readonly when: string;
	/** The machine-readable time, for `<time dateTime>`. */
	readonly dateTime: string;
	/** "via agent · pi" and the like; empty when the hub says nothing. */
	readonly via: string;
	readonly subject: string;
	readonly details: readonly { readonly key: string; readonly value: string }[];
}
