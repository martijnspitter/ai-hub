/**
 * How well `query` matches `text` as a fuzzy search: null when its letters don't appear in order, otherwise a score
 * (higher is better) that rewards a prefix, the start of a word and consecutive letters, and prefers shorter texts.
 * An empty query matches everything with 0.
 */
export function fuzzyScore(query: string, text: string): number | null {
	const needle = query.trim().toLowerCase();
	if (needle === "") {
		return 0;
	}
	const haystack = text.toLowerCase();
	let score = 0;
	let from = 0;
	let previous = -2;
	for (const letter of needle) {
		const at = haystack.indexOf(letter, from);
		if (at === -1) {
			return null;
		}
		const wordStart = at === 0 || /[\s\-_/@.#]/.test(haystack.charAt(at - 1));
		score += 1;
		if (at === previous + 1) {
			score += 3;
		}
		if (wordStart) {
			score += 4;
		}
		if (at === 0) {
			score += 4;
		}
		previous = at;
		from = at + 1;
	}
	return score - haystack.length / 100;
}
