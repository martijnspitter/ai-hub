import { describe, expect, it } from "vitest";
import type { SearchHit, SearchResults } from "../../types/search.types";
import {
	hitPath,
	toChipViewModels,
	toSearchHitViewModel,
	toSearchPreviews,
	toSearchState,
} from "../search.mapper";

const hit = (overrides: Partial<SearchHit> = {}): SearchHit => ({
	threadId: "msg_1",
	space: { id: "spc_1", kind: "channel", name: "dev" },
	title: "Which migration do we run first?",
	state: "open",
	lastActivityAt: "2026-12-01T10:20:00Z",
	replyCount: 2,
	matchCount: 2,
	messageId: "msg_2",
	snippet: "We decided the <mark>migration</mark> goes out",
	...overrides,
});

describe("hitPath", () => {
	it("opens a channel's thread at the matching message", () => {
		expect(hitPath(hit(), null)).toBe("/channels/dev/threads/msg_1?message=msg_2");
	});

	it("opens a direct conversation's thread, and your agent's conversation as /me", () => {
		const direct = hit({ space: { id: "spc_9", kind: "direct", name: null } });
		expect(hitPath(direct, "spc_other")).toBe("/direct/spc_9/threads/msg_1?message=msg_2");
		expect(hitPath(direct, "spc_9")).toBe("/me/threads/msg_1?message=msg_2");
	});

	it("opens a swarm channel (read-only, no message to scroll to) and tolerates a kind it doesn't know", () => {
		expect(hitPath(hit({ space: { id: "spc_s", kind: "swarm", name: null } }), null)).toBe(
			"/swarms/spc_s",
		);
		expect(hitPath(hit({ space: { id: "spc_x", kind: "future", name: null } }), null)).toBe("/");
	});

	it("encodes ids", () => {
		expect(hitPath(hit({ messageId: "a b" }), null)).toBe(
			"/channels/dev/threads/msg_1?message=a%20b",
		);
	});
});

describe("toSearchHitViewModel", () => {
	it("shows the title, where it is, the snippet in segments and a meta line", () => {
		const row = toSearchHitViewModel(hit(), null);
		expect(row).toMatchObject({
			id: "msg_1",
			title: "Which migration do we run first?",
			where: "#dev",
			path: "/channels/dev/threads/msg_1?message=msg_2",
		});
		expect(row.segments.filter((s) => s.mark).map((s) => s.text)).toEqual(["migration"]);
		expect(row.meta).toContain("2 matches");
		expect(row.meta).toContain("2 replies");
	});

	it("says a deleted root has no title", () => {
		expect(toSearchHitViewModel(hit({ title: "" }), null).title).toBe("(deleted message)");
	});

	it("uses the singular for one match and one reply", () => {
		const meta = toSearchHitViewModel(hit({ matchCount: 1, replyCount: 1 }), null).meta;
		expect(meta).toContain("1 match ·");
		expect(meta).toContain("1 reply");
	});
});

describe("toChipViewModels", () => {
	it("gives each operator a chip with the query that is left without it", () => {
		expect(toChipViewModels("x in:#dev from:@anna")).toEqual([
			{ key: "2:in:#dev", raw: "in:#dev", withoutQuery: "x from:@anna" },
			{ key: "10:from:@anna", raw: "from:@anna", withoutQuery: "x in:#dev" },
		]);
	});
});

describe("toSearchState and toSearchPreviews", () => {
	const results: SearchResults = { query: "migration", hits: [hit()], nextCursor: null };

	it("is ready once the answer for exactly this query is in, loading before, failed on a failure", () => {
		expect(toSearchState(results, "done", " migration ")).toBe("ready");
		expect(toSearchState(results, "pending", "migrations")).toBe("loading");
		expect(toSearchState(null, null, "migration")).toBe("loading");
		expect(toSearchState(results, "failed", "migration")).toBe("failed");
	});

	it("previews only the hits of the current query, one line each", () => {
		const [preview] = toSearchPreviews(results, "migration", null);
		expect(preview).toMatchObject({
			path: "/channels/dev/threads/msg_1?message=msg_2",
			title: "Which migration do we run first?",
		});
		expect(preview?.hint).toBe("#dev · We decided the migration goes out");
		expect(toSearchPreviews(results, "mig", null)).toEqual([]);
	});
});
