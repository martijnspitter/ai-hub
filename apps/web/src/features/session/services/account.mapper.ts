/** Up to two capitals from a display name ("Anna Berg" → "AB", "anna" → "A"). */
export function initialsOf(displayName: string): string {
	const words = displayName.trim().split(/\s+/).filter(Boolean);
	const letters = words.length > 1 ? [words[0], words[words.length - 1]] : [words[0]];
	return letters
		.map((word) => (word ? ([...word][0] ?? "") : ""))
		.join("")
		.toUpperCase();
}
