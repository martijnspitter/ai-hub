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

/** The mention (`@`) or command (`/`, #668) being typed: the prefix after the trigger that ends at the caret, with where it starts. */
export interface MentionQuery {
	/** Index of the trigger. */
	readonly start: number;
	readonly prefix: string;
	readonly trigger: "@" | "/";
}

/** The mention being typed at the caret, if the word before it starts with @. */
export function mentionQueryAt(text: string, caret: number): MentionQuery | null {
	const before = text.slice(0, caret);
	const match = /(^|\s|[(,;])@([a-z0-9._/-]*)$/i.exec(before);
	if (!match) {
		return null;
	}
	const prefix = match[2] ?? "";
	return { start: caret - prefix.length - 1, prefix, trigger: "@" };
}

/** An extension command being typed (#668): a `/` at the very start of the text, up to the caret and before any space. */
export function slashQueryAt(text: string, caret: number): MentionQuery | null {
	const match = /^\/([a-z0-9/-]*)$/i.exec(text.slice(0, caret));
	return match ? { start: 0, prefix: match[1] ?? "", trigger: "/" } : null;
}

/**
 * What completing the mention or command being typed replaces and with what: the trigger and the prefix typed after it
 * (the characters before the caret), with `@handle ` (`/id `). The editor does the replacing (`replaceBeforeCaret`).
 */
export function completionOf(
	query: MentionQuery,
	handle: string,
): { readonly length: number; readonly text: string } {
	return { length: 1 + query.prefix.length, text: `${query.trigger}${handle} ` };
}
