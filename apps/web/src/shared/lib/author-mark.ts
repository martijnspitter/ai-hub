// What marks an author in words and colour wherever they are listed (#160): the unit colour of a person (an agent
// takes its owner's) and the initials of a round avatar. Pure.

/** How many unit colours the design tokens define (`--color-unit-1` … `--color-unit-8`). */
export const unitCount = 8;

/** A person's unit colour, "1"–"8": the same id always gets the same colour (FNV-1a over the id). */
export function unitOf(personId: string): string {
	let hash = 0x811c9dc5;
	for (let i = 0; i < personId.length; i++) {
		hash ^= personId.charCodeAt(i);
		hash = Math.imul(hash, 0x01000193);
	}
	return String(((hash >>> 0) % unitCount) + 1);
}

/** Up to two initials from a display name: "Anna de Vries" → "AD". */
export function initialsOf(displayName: string): string {
	return displayName
		.split(/\s+/)
		.filter((word) => word !== "")
		.slice(0, 2)
		.map((word) => Array.from(word)[0] ?? "")
		.join("")
		.toUpperCase();
}
