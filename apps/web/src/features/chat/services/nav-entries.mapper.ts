/** A space as the sidebar lists it. */
export interface NavCandidate {
	readonly spaceId: string;
	readonly unread: number;
}

/** How many direct conversations the sidebar holds before "New" is the way to the older ones. */
export const recentDirectCount = 10;

const starredFirst = <T extends NavCandidate>(
	entries: readonly T[],
	starred: readonly string[],
) => {
	const isStarred = (entry: T) => starred.includes(entry.spaceId);
	return [...entries.filter(isStarred), ...entries.filter((entry) => !isStarred(entry))];
};

/**
 * The sidebar's direct conversations (docs/design/05, #282): the `recentDirectCount` most recent ones (`entries` is
 * latest activity first), plus every older one that is unread, starred or open (so it never vanishes under you). Starred
 * ones come first (pin to top), the rest in the order given. Anyone older is reached through "New" or `⌘K`.
 */
export function directNavEntries<T extends NavCandidate>(
	entries: readonly T[],
	starred: readonly string[],
	currentSpaceId: string | null,
): T[] {
	const shown = entries.filter(
		(entry, index) =>
			index < recentDirectCount ||
			entry.unread > 0 ||
			starred.includes(entry.spaceId) ||
			entry.spaceId === currentSpaceId,
	);
	return starredFirst(shown, starred);
}

/** The sidebar's channels: every one you are a member of, as given (alphabetical), starred ones first. */
export function channelNavEntries<T extends NavCandidate>(
	entries: readonly T[],
	starred: readonly string[],
): T[] {
	return starredFirst(entries, starred);
}
