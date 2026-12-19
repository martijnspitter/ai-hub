import { describe, expect, it } from "vitest";
import type { Message } from "@/features/channels";
import { toQuoteViewModel } from "../quote.mapper";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

const anchored: Message = {
	id: "msg_2",
	threadId: "msg_root",
	channelId: "spc_dev",
	author: anna,
	body: "Why no delay?",
	via: null,
	createdAt: "2026-12-18T10:50:00Z",
	version: 1,
	anchor: {
		kind: "diff",
		diff_id: "art_1",
		path: "src/jobs/retry.ts",
		side: "new",
		line: 9,
		end_line: 10,
	},
	quote: {
		path: "src/jobs/retry.ts",
		lines: [
			{ t: " ", o: 8, n: 8, s: "function a() {", context: true },
			{ t: "+", n: 9, s: "  retry();" },
			{ t: "+", n: 10, withheld: true },
			{ t: " ", o: 9, n: 11, s: "}", context: true },
		],
		truncated: true,
	},
};

describe("toQuoteViewModel", () => {
	it("quotes the anchored rows, not the context around them, and says what was cut or withheld", () => {
		const quote = toQuoteViewModel(anchored, "/channels/dev/threads/msg_root");
		expect(quote).toMatchObject({
			path: "src/jobs/retry.ts",
			label: "Lines 9–10",
			more: "The quote is cut short.",
			withheld: "Some rows are not shown: they hold what a message may not.",
		});
		expect(quote?.rows.map((row) => [row.sign, row.number, row.text, row.withheld])).toEqual([
			["+", "9", "  retry();", false],
			["+", "10", "", true],
		]);
	});

	it("links to the diff beside the thread, at the line", () => {
		const href = toQuoteViewModel(anchored, "/channels/dev/threads/msg_root")?.href ?? "";
		const url = new URL(href, "http://hub.test");
		expect(url.pathname).toBe("/channels/dev/threads/msg_root");
		expect(url.searchParams.get("panel")).toBe("diff:art_1");
		expect(url.searchParams.get("file")).toBe("src/jobs/retry.ts");
		expect(url.searchParams.get("line")).toBe("R9");
	});

	it("has no link where the thread's place is unknown, and nothing for a message with no anchor or a deleted one", () => {
		expect(toQuoteViewModel(anchored, "")?.href).toBeNull();
		const { anchor: _a, quote: _q, ...plain } = anchored;
		expect(toQuoteViewModel(plain, "/t")).toBeNull();
		expect(toQuoteViewModel({ ...anchored, deleted: { at: "x", by: anna } }, "/t")).toBeNull();
	});
});
