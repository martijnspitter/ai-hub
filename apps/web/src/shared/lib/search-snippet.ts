// A search hit's snippet: about 160 characters of a message with each match between `<mark>` and `</mark>`, "the only
// markup: render everything else as text" (the `search` operation). The app turns it into segments and draws each as text
// (a `<mark>` element for the matches), so server text never reaches the DOM as HTML. Pure.

export interface SnippetSegment {
	readonly text: string;
	readonly mark: boolean;
}

const markTag = /<\/?mark>/g;

/** The snippet's segments, in order. Any other `<…>` stays literal text; an unclosed mark ends with the snippet. */
export function parseSnippet(snippet: string): SnippetSegment[] {
	const segments: SnippetSegment[] = [];
	let mark = false;
	let last = 0;
	const push = (end: number) => {
		const text = snippet.slice(last, end);
		if (text !== "") {
			segments.push({ text, mark });
		}
	};
	for (const tag of snippet.matchAll(markTag)) {
		push(tag.index);
		mark = tag[0] === "<mark>";
		last = tag.index + tag[0].length;
	}
	push(snippet.length);
	return segments;
}

/** The snippet as plain text, for a place with no room for marks (a list row's hint). */
export function snippetText(snippet: string): string {
	return snippet.replace(markTag, "");
}
