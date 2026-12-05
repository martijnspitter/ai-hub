/** A thread that matches a search, with its best matching message as a snippet (`search`). */
export interface SearchHit {
	readonly threadId: string;
	readonly space: { readonly id: string; readonly kind: string; readonly name: string | null };
	readonly title: string;
	readonly state: string;
	readonly lastActivityAt: string;
	readonly replyCount: number;
	readonly matchCount: number;
	/** The best matching message: the thread opens scrolled to it. */
	readonly messageId: string;
	/** The server's snippet, with `<mark>…</mark>` around each match. Parse it, never inject it. */
	readonly snippet: string;
}

/** One page of a search. */
export interface SearchPage {
	readonly hits: SearchHit[];
	readonly nextCursor: string | null;
}

export interface SearchRequest {
	/** The view scope the answer belongs to. */
	readonly scope: string;
	readonly query: string;
	/** The cursor of the page to add after the ones read, or null for the first page. */
	readonly after: string | null;
	readonly limit: number;
	/** Cancels the read when a newer one starts. */
	readonly signal?: AbortSignal;
}

/** What a view scope read of a search. */
export interface SearchResults {
	/** The query these hits answer. */
	readonly query: string;
	readonly hits: SearchHit[];
	readonly nextCursor: string | null;
}

export interface SearchSnippetSegment {
	readonly text: string;
	readonly mark: boolean;
}

export interface SearchHitViewModel {
	readonly id: string;
	readonly title: string;
	/** Where the thread is: `#dev`, "Direct", "Swarm". */
	readonly where: string;
	readonly segments: readonly SearchSnippetSegment[];
	/** `2 matches · 3 replies · Dec 1, 2026`. */
	readonly meta: string;
	/** The thread, scrolled to the matching message. */
	readonly path: string;
}

export interface SearchChipViewModel {
	readonly key: string;
	readonly raw: string;
	/** The query without this chip. */
	readonly withoutQuery: string;
}

/** A hit as one line of the command centre. */
export interface SearchPreview {
	readonly path: string;
	readonly title: string;
	readonly hint: string;
}
