import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { searchLoaded } from "../../store/search.slice";
import type { SearchHit } from "../../types/search.types";
import { createSearchHandler, SearchCommand } from "../search.command";

const hit: SearchHit = {
	threadId: "msg_1",
	space: { id: "spc_1", kind: "channel", name: "dev" },
	title: "Which migration?",
	state: "open",
	lastActivityAt: "2026-12-01T10:20:00Z",
	replyCount: 2,
	matchCount: 1,
	messageId: "msg_2",
	snippet: "the <mark>migration</mark>",
};

describe("SearchCommand handler", () => {
	it("is the remote search command", () => {
		expect(SearchCommand({ scope: "s", query: "x", after: null, limit: 5 })).toMatchObject({
			type: "search",
			kind: "remote",
		});
	});

	it("asks for the page and dispatches it once, for the scope", async () => {
		const dispatched: UnknownAction[] = [];
		const asked: unknown[][] = [];
		const signal = new AbortController().signal;
		const handler = createSearchHandler({
			search: async (...args) => {
				asked.push(args);
				return { hits: [hit], nextCursor: "c2" };
			},
			readContext: async () => [],
		});

		await handler(
			SearchCommand({ scope: "s1", query: "migration", after: null, limit: 5, signal }),
			{
				dispatch: (action) => dispatched.push(action),
			},
		);

		expect(asked).toEqual([["migration", null, 5, signal]]);
		expect(dispatched).toEqual([
			searchLoaded({
				scope: "s1",
				query: "migration",
				hits: [hit],
				nextCursor: "c2",
				append: false,
			}),
		]);
	});

	it("marks a further page as an addition", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createSearchHandler({
			search: async () => ({ hits: [], nextCursor: null }),
			readContext: async () => [],
		});
		await handler(SearchCommand({ scope: "s1", query: "q", after: "c2", limit: 20 }), {
			dispatch: (action) => dispatched.push(action),
		});
		expect(dispatched).toEqual([
			searchLoaded({ scope: "s1", query: "q", hits: [], nextCursor: null, append: true }),
		]);
	});
});
