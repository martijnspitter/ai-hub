import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { SearchHit } from "../../types/search.types";
import { searchContextLoaded, searchLoaded, searchReducer } from "../search.slice";

const hit = (id: string): SearchHit => ({
	threadId: id,
	space: { id: "spc_1", kind: "channel", name: "dev" },
	title: id,
	state: "open",
	lastActivityAt: "2026-12-01T10:20:00Z",
	replyCount: 0,
	matchCount: 1,
	messageId: `${id}_m`,
	snippet: "x",
});

const empty = searchReducer(undefined, { type: "init" });
const load = (
	state: typeof empty,
	query: string,
	ids: string[],
	append = false,
	nextCursor: string | null = null,
) =>
	searchReducer(
		state,
		searchLoaded({ scope: "s1", query, hits: ids.map(hit), nextCursor, append }),
	);

describe("search slice", () => {
	it("keeps what a scope read, and replaces it by the next read", () => {
		const first = load(empty, "a", ["t1", "t2"], false, "c2");
		expect(first.results.s1).toMatchObject({ query: "a", nextCursor: "c2" });
		const second = load(first, "ab", ["t3"]);
		expect(second.results.s1?.hits.map((h) => h.threadId)).toEqual(["t3"]);
	});

	it("adds a further page of the same query without repeating a thread", () => {
		const first = load(empty, "a", ["t1", "t2"], false, "c2");
		const more = load(first, "a", ["t2", "t3"], true, null);
		expect(more.results.s1?.hits.map((h) => h.threadId)).toEqual(["t1", "t2", "t3"]);
		expect(more.results.s1?.nextCursor).toBeNull();
	});

	it("starts over when a page arrives for another query than the one read", () => {
		const first = load(empty, "a", ["t1"], false, "c2");
		const late = load(first, "b", ["t9"], true);
		expect(late.results.s1?.hits.map((h) => h.threadId)).toEqual(["t9"]);
	});

	it("keeps the context around a hit by scope and drops a scope's state when its view ends", () => {
		const context = {
			threadId: "t1",
			messageId: "t1_m",
			messages: [{ id: "t1_m", author: "Anna", body: "x" }],
		};
		let state = load(empty, "a", ["t1"]);
		state = searchReducer(state, searchContextLoaded({ scope: "s1", context }));
		expect(state.contexts.s1).toEqual(context);
		state = searchReducer(state, viewScopeEnded("s1"));
		expect(state).toEqual(empty);
	});

	it("resets on sign out", () => {
		expect(searchReducer(load(empty, "a", ["t1"]), signedOut())).toEqual(empty);
	});
});
