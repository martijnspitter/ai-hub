import { describe, expect, it } from "vitest";
import type { InboxRecord } from "../../types/inbox.types";
import { toThreadLinkPath } from "../thread-link.mapper";

const record = (threadId: string, spaceId: string, channelName: string | null): InboxRecord => ({
	channelName,
	item: {
		id: `inb_${threadId}`,
		kind: "reply",
		state: "pending",
		messageId: threadId,
		threadId,
		spaceId,
		createdAt: "2026-12-01T10:00:00Z",
		message: null,
		ask: null,
		scheduledId: "",
		scheduled: null,
	},
});

describe("toThreadLinkPath", () => {
	const records = [record("msg_a", "spc_dev", "dev"), record("msg_b", "spc_dm", null)];

	it("leads to the thread in its channel, or in its direct conversation", () => {
		expect(toThreadLinkPath(records, "msg_a")).toBe("/channels/dev/threads/msg_a");
		expect(toThreadLinkPath(records, "msg_b")).toBe("/direct/spc_dm/threads/msg_b");
	});

	it("leads to the inbox for a thread with no open item", () => {
		expect(toThreadLinkPath(records, "msg_gone")).toBe("/inbox");
		expect(toThreadLinkPath([], "msg_a")).toBe("/inbox");
	});
});
