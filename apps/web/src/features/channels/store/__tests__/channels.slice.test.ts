import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import { channelsReducer, selectChannelByName, selectChannels } from "../channels.slice";
import { channelsLoaded, channelThreadsLoaded } from "../snapshots";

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

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

const bootstrap: HubBootstrap = {
	me: {
		user: {
			id: "usr_anna",
			handle: "anna",
			display_name: "Anna",
			email: "anna@acme.test",
			role: "admin",
			created_at: "2026-12-01T10:00:00Z",
		},
		agent: {
			id: "agt_anna",
			kind: "personal",
			handle: "anna/agent",
			display_name: "Anna's agent",
			created_at: "2026-12-01T10:00:00Z",
		},
		acting_as: anna,
	},
	channels: [
		{
			id: "spc_dev",
			name: "dev",
			topic: "Building the hub with the hub",
			created_by: anna,
			created_at: "2026-12-01T10:00:00Z",
			member_count: 3,
			is_member: true,
		},
	],
	seq: 42,
	inbox_pending: 0,
};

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

	it("seeds from bootstrap, list_channels and list_threads snapshots", () => {
		let state = channelsReducer(undefined, bootstrapReceived(bootstrap));
		state = channelsReducer(
			state,
			channelsLoaded([
				{ id: "spc_dev", name: "dev", topic: "Building the hub with the hub" },
				{ id: "spc_web", name: "web-app", topic: "" },
			]),
		);
		state = channelsReducer(
			state,
			channelThreadsLoaded({
				channel: { id: "spc_random", name: "random", topic: "Anything" },
				threads: [],
				nextCursor: null,
			}),
		);

		expect(selectChannels({ channels: state }).map((channel) => channel.name)).toEqual([
			"dev",
			"random",
			"web-app",
		]);
		expect(selectChannelByName({ channels: state }, "random")).toEqual({
			id: "spc_random",
			name: "random",
			topic: "Anything",
		});
		expect(selectChannelByName({ channels: state }, "nope")).toBeNull();
	});

	it("forgets everything on sign-out", () => {
		const state = channelsReducer(
			channelsReducer(undefined, bootstrapReceived(bootstrap)),
			signedOut(),
		);

		expect(selectChannels({ channels: state })).toEqual([]);
	});
});
