/** The most characters a message's text may hold: the hub refuses a longer one (`message_too_long`). */
export const maxMessageLength = 40_000;

/** How many characters a text is over `limit`, counted as the hub counts them (an emoji is one, the ends trimmed); 0 when it fits. */
export function messageExcess(text: string, limit: number = maxMessageLength): number {
	// The count of UTF-16 units is never smaller, so a text that fits by it needs no walk: this runs on every key.
	return text.length <= limit ? 0 : Math.max(0, [...text.trim()].length - limit);
}
