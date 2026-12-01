import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { channelsReducer, selectChannels } from "./channels.slice";

let seq = 0;
const event = (type: string, payload: HubEvent["payload"]): HubEvent => ({
	seq: ++seq,
	id: `evt_${seq}`,
	type,
	occurred_at: "2026-12-01T10:00:00Z",
	actor: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
	subject: "space:spc_1",
	payload,
});

const created = (id: string, name: string, topic?: string) =>
	event("channel.created", {
		space_id: id,
		name,
		created_by: "usr_anna",
		...(topic ? { topic } : {}),
	});

describe("channels slice", () => {
	it("projects channel.created events, sorted by name", () => {
		const state = channelsReducer(
			undefined,
			eventsReceived([
				created("spc_2", "web-app", "The web app"),
				event("message.posted", { message_id: "msg_1" }),
				created("spc_1", "dev"),
			]),
		);

		expect(selectChannels({ channels: state })).toEqual([
			{ id: "spc_1", name: "dev", topic: "" },
			{ id: "spc_2", name: "web-app", topic: "The web app" },
		]);
	});

	it("is idempotent when an event is delivered twice", () => {
		const once = created("spc_1", "dev");
		const state = channelsReducer(undefined, eventsReceived([once, once]));

		expect(selectChannels({ channels: state })).toHaveLength(1);
	});
});
