import { describe, expect, it } from "vitest";
import type { Message, ThreadSummary } from "@/features/channels";
import { threadTitle, toStateHint, toThreadListItemViewModels } from "../thread-list.mapper";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

function summary(
	id: string,
	body: string,
	replyCount: number,
	lastActivityAt: string,
): ThreadSummary {
	const root: Message = {
		id,
		threadId: id,
		channelId: "spc_dev",
		author: anna,
		body,
		via: null,
		createdAt: "2026-12-01T09:00:00Z",
		version: 1,
	};
	return {
		id,
		channelId: "spc_dev",
		root,
		replyCount,
		lastActivityAt,
		state: "open",
		nothingOpen: false,
	};
}

describe("toThreadListItemViewModels", () => {
	it("lists threads latest activity first, with replies, unread and the open one (#159)", () => {
		const items = toThreadListItemViewModels(
			[
				summary("msg_a", "Older one", 0, "2026-12-01T10:00:00Z"),
				summary("msg_b", "Newer one", 1, "2026-12-01T11:00:00Z"),
				summary("msg_c", "Busy one", 3, "2026-12-01T10:30:00Z"),
			],
			"msg_c",
			{ msg_a: 2 },
			"usr_bob",
		);

		expect(items.map((item) => [item.title, item.byline, item.unread, item.isOpen])).toEqual([
			["Newer one", "Anna · 1 reply", null, false],
			["Busy one", "Anna · 3 replies", null, true],
			["Older one", "Anna · No replies", "2 unread", false],
		]);
	});

	it("calls your own threads yours (#160)", () => {
		const [item] = toThreadListItemViewModels(
			[summary("msg_a", "Mine", 0, "2026-12-01T10:00:00Z")],
			null,
			{},
			"usr_anna",
		);
		expect(item?.byline).toBe("You · No replies");
	});

	it("titles a deleted first message as deleted", () => {
		const deleted = summary("msg_a", "", 0, "2026-12-01T10:00:00Z");
		const [item] = toThreadListItemViewModels(
			[
				{
					...deleted,
					root: { ...deleted.root, deleted: { at: "2026-12-01T10:01:00Z", by: anna } },
				},
			],
			null,
			{},
			null,
		);
		expect(item?.title).toBe("Message deleted");
	});
});

describe("threadTitle", () => {
	it("takes the first line with text, without Markdown marks", () => {
		expect(threadTitle("\n## **Plan** for `#159`\nmore")).toBe("Plan for #159");
		expect(threadTitle("> quoted\n")).toBe("quoted");
		expect(threadTitle("- [x] item")).toBe("[x] item");
	});

	it("skips code unless the message is only code", () => {
		expect(threadTitle("```go\nfunc main() {}\n```\nThe fix")).toBe("The fix");
		expect(threadTitle("```go\n\nfunc main() {}\n```")).toBe("func main() {}");
		expect(threadTitle("   ")).toBe("(no text)");
	});
});

describe("a thread's state (#287)", () => {
	it("marks closed and archived threads in the list, not open ones", () => {
		const items = toThreadListItemViewModels(
			[
				{ ...summary("msg_a", "Open", 0, "2026-12-01T10:00:00Z") },
				{ ...summary("msg_b", "Done", 0, "2026-12-01T11:00:00Z"), state: "closed" },
				{ ...summary("msg_c", "Away", 0, "2026-12-01T09:00:00Z"), state: "archived" },
			],
			null,
			{},
			null,
		);

		expect(items.map((item) => [item.title, item.stateLabel])).toEqual([
			["Done", "Closed"],
			["Open", null],
			["Away", "Archived"],
		]);
	});

	it("says when and why a thread was closed", () => {
		expect(toStateHint({ state: "open" })).toBe("");
		expect(
			toStateHint({ state: "closed", closeReason: "inactive", closedAt: "2026-12-01T10:00:00Z" }),
		).toContain("after a long quiet");
		expect(toStateHint({ state: "archived", archivedAt: "2026-12-03T10:00:00Z" })).toMatch(
			/^Archived /,
		);
	});
});
