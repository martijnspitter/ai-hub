/** A space as the sidebar lists it, before the fold. */
export interface NavCandidate {
	readonly spaceId: string;
	readonly unread: number;
}

/**
 * C's rule (docs/design/05-information-architecture.md): the sidebar shows the spaces you starred and the ones with
 * unread items, plus the one that is open (so it never vanishes under you); the rest is behind "All …". Starred first,
 * then the order given.
 */
export function visibleNavEntries<T extends NavCandidate>(
	entries: readonly T[],
	starred: readonly string[],
	currentSpaceId: string | null,
): T[] {
	const isStarred = (entry: T) => starred.includes(entry.spaceId);
	const shown = entries.filter(
		(entry) => isStarred(entry) || entry.unread > 0 || entry.spaceId === currentSpaceId,
	);
	return [...shown.filter(isStarred), ...shown.filter((entry) => !isStarred(entry))];
}
