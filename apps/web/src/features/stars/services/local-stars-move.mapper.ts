/** What the web knows of the spaces when the local stars move. */
export interface KnownSpaces {
	readonly channels: readonly { readonly id: string; readonly name: string }[];
	readonly conversationIds: readonly string[];
	/** Ids the hub already has starred. */
	readonly starred: readonly string[];
}

/** A star to send: its space and whether it is a channel or a direct conversation. */
export interface StarToSend {
	readonly kind: "channel" | "direct";
	readonly spaceId: string;
}

/**
 * The stars to send for the ones this browser kept (#663): each entry matches a channel by id or by name (the oldest
 * entries are names), or a direct conversation by id. What the hub has starred already is not sent, and nothing is ever
 * unstarred, so another browser's choices stand. Entries that match nothing (a space that is gone) are dropped.
 */
export function starsToSend(local: readonly string[], known: KnownSpaces): StarToSend[] {
	const out = new Map<string, StarToSend>();
	for (const entry of local) {
		const name = entry.replace(/^#/, "");
		const channel = known.channels.find((c) => c.id === entry || c.name === name);
		const star: StarToSend | null = channel
			? { kind: "channel", spaceId: channel.id }
			: known.conversationIds.includes(entry)
				? { kind: "direct", spaceId: entry }
				: null;
		if (star && !known.starred.includes(star.spaceId)) out.set(star.spaceId, star);
	}
	return [...out.values()];
}
