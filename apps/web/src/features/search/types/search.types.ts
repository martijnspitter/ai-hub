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

/** One message of the context around a hit (`get_thread` with `around`). */
export interface SearchContextMessage {
	readonly id: string;
	readonly author: string;
	readonly body: string;
}

/** What a view scope read around a hit: the messages before and after it, and the hit itself among them. */
export interface SearchContext {
	readonly threadId: string;
	readonly messageId: string;
	readonly messages: SearchContextMessage[];
}

export interface SearchContextRequest {
	/** The view scope the answer belongs to. */
	readonly scope: string;
	readonly threadId: string;
	readonly messageId: string;
	readonly signal?: AbortSignal;
}

export interface SearchSnippetSegment {
	readonly text: string;
	readonly mark: boolean;
}

/** The detail pane of a hit: the message before, the match with its matches marked, the message after. */
export interface SearchContextViewModel {
	readonly before: readonly {
		readonly id: string;
		readonly author: string;
		readonly text: string;
	}[];
	readonly match: {
		readonly id: string;
		readonly author: string;
		readonly segments: readonly SearchSnippetSegment[];
	} | null;
	readonly after: readonly {
		readonly id: string;
		readonly author: string;
		readonly text: string;
	}[];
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
