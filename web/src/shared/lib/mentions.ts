// @mentions in message text: `@anna` is a person, `@anna/agent` their agent (handles as the hub resolves them).

/** A run of message text: plain, or a mention (the handle without its @). */
export type TextSegment =
	| { readonly kind: "text"; readonly text: string }
	| { readonly kind: "mention"; readonly handle: string };

const mention = /(^|[^\w@/.])@([a-z0-9][a-z0-9._-]*(?:\/agent)?)/gi;

/** Splits text into plain runs and mentions. An @ inside a word (an email address) is not a mention. */
export function splitMentions(text: string): TextSegment[] {
	const out: TextSegment[] = [];
	let at = 0;
	for (const match of text.matchAll(mention)) {
		const [, before = "", handle = ""] = match;
		const start = (match.index ?? 0) + before.length;
		if (start > at) {
			out.push({ kind: "text", text: text.slice(at, start) });
		}
		// Trailing punctuation ("thanks @anna.") belongs to the text, not the handle.
		const clean = handle.replace(/[._-]+$/, "");
		out.push({ kind: "mention", handle: clean });
		at = start + 1 + clean.length;
	}
	if (at < text.length) {
		out.push({ kind: "text", text: text.slice(at) });
	}
	return out;
}

/** The mention being typed: the handle prefix after the @ that ends at the caret, with where it starts. */
export interface MentionQuery {
	/** Index of the @. */
	readonly start: number;
	readonly prefix: string;
}

/** The mention being typed at the caret, if the word before it starts with @. */
export function mentionQueryAt(text: string, caret: number): MentionQuery | null {
	const before = text.slice(0, caret);
	const match = /(^|\s|[(,;])@([a-z0-9._/-]*)$/i.exec(before);
	if (!match) {
		return null;
	}
	const prefix = match[2] ?? "";
	return { start: caret - prefix.length - 1, prefix };
}

/** Replaces the mention being typed with `@handle ` and returns the new text and caret. */
export function completeMention(
	text: string,
	query: MentionQuery,
	caret: number,
	handle: string,
): { readonly text: string; readonly caret: number } {
	const inserted = `@${handle} `;
	return {
		text: text.slice(0, query.start) + inserted + text.slice(caret),
		caret: query.start + inserted.length,
	};
}
