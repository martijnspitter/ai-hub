import { describe, expect, it } from "vitest";
import type { SearchHit, SearchResults } from "../../types/search.types";
import {
	hitPath,
	toChipViewModels,
	toSearchContextViewModel,
	toSearchPreviews,
	toSearchRequestQuery,
	toSearchState,
	toSearchViewData,
	toWhereOptions,
	whereAll,
	whereDirect,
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

describe("toSearchRequestQuery", () => {
	it("sends the typed query, narrowed to a channel the dropdown names, and nothing when nothing is typed", () => {
		expect(toSearchRequestQuery(" migration ", whereAll)).toBe("migration");
		expect(toSearchRequestQuery("migration", whereDirect)).toBe("migration");
		expect(toSearchRequestQuery("migration", "channel:dev")).toBe("migration in:#dev");
		expect(toSearchRequestQuery("  ", "channel:dev")).toBe("");
	});
});

describe("toWhereOptions", () => {
	it("lists everywhere first, then direct conversations, then the channels", () => {
		expect(toWhereOptions(["dev", "ops"]).map((option) => option.id)).toEqual([
			"all",
			"direct",
			"channel:dev",
			"channel:ops",
		]);
	});
});

describe("toSearchViewData", () => {
	const base = {
		status: "done" as const,
		query: "migration",
		where: whereAll,
		channelNames: ["dev"],
		selfId: null,
		origin: "https://hub.example",
	};
	const results: SearchResults = {
		query: "migration",
		hits: [hit(), hit({ threadId: "msg_d", space: { id: "spc_d", kind: "direct", name: null } })],
		nextCursor: null,
	};

	it("is idle until something is typed, with the dropdown and no items", () => {
		const data = toSearchViewData({ ...base, results: null, query: " " });
		expect(data).toMatchObject({ state: "idle", items: [] });
		expect(data.options).toHaveLength(3);
	});

	it("is loading until the answer for the query sent is in, ready after, failed on a failure", () => {
		expect(toSearchViewData({ ...base, results: null, status: "pending" }).state).toBe("loading");
		expect(toSearchViewData({ ...base, results }).state).toBe("ready");
		expect(toSearchViewData({ ...base, results, status: "failed" }).state).toBe("failed");
		// A channel narrows the query that was sent: the answer for the plain one is not its answer.
		expect(toSearchViewData({ ...base, results, where: "channel:dev" }).state).toBe("loading");
	});

	it("gives each hit the actions ↵, ⌘↵ and ⌘K run, and what the detail pane needs", () => {
		const [first] = toSearchViewData({ ...base, results }).items;
		expect(first).toMatchObject({
			id: "msg_1",
			label: "Which migration do we run first?",
			actions: {
				primary: {
					actionId: "search.openResult",
					data: { path: "/channels/dev/threads/msg_1?message=msg_2" },
				},
				secondary: {
					actionId: "search.openResultInPanel",
					data: { path: "/channels/dev/threads/msg_1?message=msg_2&panel=overview" },
					stays: true,
				},
				more: [
					{
						actionId: "search.askAgent",
						data: { messageId: "msg_2", path: "/channels/dev/threads/msg_1" },
					},
					{
						actionId: "search.copyLink",
						data: { text: "https://hub.example/channels/dev/threads/msg_1?message=msg_2" },
					},
				],
			},
			detail: { threadId: "msg_1", messageId: "msg_2" },
		});
		expect(first?.hint).toMatch(/^#dev · .*2026.* · 2 matches$/);
	});

	it("offers 'Ask my agent about this' only where you can post: not on a swarm's read-only channel", () => {
		const swarm = hit({ space: { id: "spc_s", kind: "swarm", name: null } });
		const [item] = toSearchViewData({ ...base, results: { ...results, hits: [swarm] } }).items;
		expect(item?.actions.more?.map((action) => action.actionId)).toEqual(["search.copyLink"]);
	});

	it("narrows to direct conversations on the client, since the hub has no operator for them", () => {
		const items = toSearchViewData({ ...base, results, where: whereDirect }).items;
		expect(items.map((item) => item.id)).toEqual(["msg_d"]);
	});

	it("shows the query's operators as chips", () => {
		const data = toSearchViewData({
			...base,
			results: null,
			query: "migration in:#dev",
			status: "pending",
		});
		expect(data.chips).toEqual([
			{ key: "10:in:#dev", label: "in:#dev", withoutQuery: "migration" },
		]);
	});
});

describe("toSearchContextViewModel", () => {
	const context = {
		threadId: "msg_1",
		messageId: "msg_2",
		messages: [
			{ id: "msg_1", author: "Anna", body: "root" },
			{ id: "msg_2", author: "Bob", body: "the migration" },
			{ id: "msg_3", author: "Anna", body: "after" },
		],
	};

	it("shows the match with its matches marked and one message before and after it", () => {
		const model = toSearchContextViewModel(context, "msg_1", "msg_2", "the <mark>migration</mark>");
		expect(model.before).toEqual([{ id: "msg_1", author: "Anna", text: "root" }]);
		expect(model.after).toEqual([{ id: "msg_3", author: "Anna", text: "after" }]);
		expect(model.match).toEqual({
			id: "msg_2",
			author: "Bob",
			segments: [
				{ text: "the ", mark: false },
				{ text: "migration", mark: true },
			],
		});
	});

	it("shows nothing for a context that is for another hit", () => {
		expect(toSearchContextViewModel(context, "msg_1", "msg_9", "x")).toEqual({
			before: [],
			match: null,
			after: [],
		});
		expect(toSearchContextViewModel(null, "msg_1", "msg_2", "x").match).toBeNull();
	});
});
