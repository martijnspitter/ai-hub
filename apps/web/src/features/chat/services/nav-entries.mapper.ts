/** A space as the sidebar lists it. */
export interface NavCandidate {
	readonly spaceId: string;
	readonly unread: number;
}

/** How many direct conversations the sidebar holds before "New" is the way to the older ones. */
const recentDirectCount = 10;

/**
 * The sidebar's direct conversations (docs/design/05, #282): the `recentDirectCount` most recent unstarred ones
 * (`entries` is latest activity first), plus every older one that is unread or open (so it never vanishes under you).
 * Starred conversations are in Starred (#655) and don't count towards the ten. Anyone older is reached through "New" or `⌘K`.
 */
export function directNavEntries<T extends NavCandidate>(
	entries: readonly T[],
	starred: readonly string[],
	currentSpaceId: string | null,
): T[] {
	return entries
		.filter((entry) => !starred.includes(entry.spaceId))
		.filter(
			(entry, index) =>
				index < recentDirectCount || entry.unread > 0 || entry.spaceId === currentSpaceId,
		);
}

/** The sidebar's channels: every one you are a member of, as given (alphabetical), without the starred ones (#655). */
export function channelNavEntries<T extends NavCandidate>(
	entries: readonly T[],
	starred: readonly string[],
): T[] {
	return entries.filter((entry) => !starred.includes(entry.spaceId));
}

/**
 * The Starred section (#655): the starred channels as given (alphabetical), then the starred conversations, latest
 * activity first. Every starred space is here and only here, however old.
 */
export function starredNavEntries<C extends NavCandidate, D extends NavCandidate>(
	channels: readonly C[],
	conversations: readonly D[],
	starred: readonly string[],
): (C | D)[] {
	const isStarred = (entry: NavCandidate) => starred.includes(entry.spaceId);
	return [...channels.filter(isStarred), ...conversations.filter(isStarred)];
}

/**
 * What a sidebar row shows for its open inbox items (#295): the count, or for a muted channel no count at all and a dot
 * while something there needs you (a mention or an ask; the hub never mutes those). Items that arrived before it was
 * muted stay in the inbox but add no count.
 */
export function unreadMarker(
	unread: number,
	muted: boolean,
	needsYou: boolean,
): { readonly count: number; readonly dot: boolean } {
	return muted ? { count: 0, dot: needsYou } : { count: unread, dot: false };
}
