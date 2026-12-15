import { describe, expect, it } from "vitest";
import type { Channel, Message, ThreadSummary } from "@/features/channels";
import type { ScheduledMessage } from "@/features/scheduled-messages";
import { placeOf, unknownThreadIds } from "../scheduled-places.mapper";

const dev: Channel = {
	id: "spc_dev",
	name: "dev",
	topic: "",
	isMember: true,
	memberCount: 3,
};
const root = {
	id: "msg_1",
	threadId: "msg_1",
	channelId: "spc_dev",
	body: "Retry queue: two retries finish together\nmore",
	version: 1,
} as unknown as Message;
const thread = { id: "msg_1", channelId: "spc_dev", root } as unknown as ThreadSummary;

function message(id: string, spaceId: string, threadId: string | null): ScheduledMessage {
	return {
		id,
		spaceId,
		threadId,
		body: "Hello",
		sendAt: "2026-12-17T08:00:00Z",
		version: 1,
		state: "pending",
		failure: null,
	};
}

const sources = { channels: [dev], directLabels: { dm_bob: "Bob" }, threads: [thread] };

describe("placeOf", () => {
	it("names a channel with its #, and the thread a reply goes to by its title", () => {
		expect(placeOf(message("sch_1", "spc_dev", "msg_1"), sources)).toEqual({
			where: "#dev",
			threadTitle: "Retry queue: two retries finish together",
		});
	});

	it("names a direct conversation by who is in it; a new thread has no title", () => {
		expect(placeOf(message("sch_2", "dm_bob", null), sources)).toEqual({
			where: "Bob",
			threadTitle: "",
		});
	});

	it("leaves out what is not known yet", () => {
		expect(placeOf(message("sch_3", "spc_unknown", "msg_9"), sources)).toEqual({
			where: "",
			threadTitle: "",
		});
	});
});

describe("unknownThreadIds", () => {
	it("lists each thread a reply goes to that the store lacks, once", () => {
		const messages = [
			message("sch_1", "spc_dev", "msg_1"),
			message("sch_2", "spc_dev", "msg_9"),
			message("sch_3", "spc_dev", "msg_9"),
			message("sch_4", "spc_dev", null),
		];
		expect(unknownThreadIds(messages, [thread])).toEqual(["msg_9"]);
	});
});
