// Makes text from the hub safe for pi's terminal and the model's prompt (#116), with the same rules as the hub
// CLI and TUI (apps/hub/internal/termsafe in Go; both test suites read apps/hub/internal/termsafe/testdata/vectors.json): C0 and C1
// control characters and DEL (newline and tab excepted) and the Unicode bidi controls show visibly as <U+XXXX>, so
// an escape sequence can't drive the terminal and a right-to-left override can't make text display differently
// from how it reads. A carriage return before a newline is dropped.

const bidiControls = new Set([
	0x061c, 0x200e, 0x200f, 0x202a, 0x202b, 0x202c, 0x202d, 0x202e, 0x2066, 0x2067, 0x2068, 0x2069,
]);

/** The characters sanitize replaces. */
export function isUnsafe(codePoint: number): boolean {
	if (codePoint === 0x0a || codePoint === 0x09) {
		return false;
	}
	return (
		codePoint < 0x20 || (codePoint >= 0x7f && codePoint <= 0x9f) || bidiControls.has(codePoint)
	);
}

/** Replaces every unsafe character with its visible form, e.g. ESC with <U+001B> and U+202E with <U+202E>. */
export function sanitize(text: string): string {
	let out = "";
	const chars = Array.from(text);
	for (const [i, char] of chars.entries()) {
		const codePoint = char.codePointAt(0) ?? 0;
		if (char === "\r" && chars[i + 1] === "\n") {
			continue;
		}
		out += isUnsafe(codePoint)
			? `<U+${codePoint.toString(16).toUpperCase().padStart(4, "0")}>`
			: char;
	}
	return out;
}
