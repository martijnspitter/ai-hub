import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import { channelsLoaded } from "@/features/channels";
import { starSettlers } from "../star-settlers";
import {
	selectStarred,
	selectStarsReady,
	starSet,
	starsReducer,
	starsSeeded,
} from "../stars.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

let seq = 0;
const starEvent = (
	spaceId: string,
	starred: boolean,
	actor: HubEvent["actor"] = anna,
): HubEvent => ({
	seq: ++seq,
	id: `evt_${seq}`,
	type: "space.star_set",
	occurred_at: "2026-12-01T10:00:00Z",
	actor,
	subject: `space:${spaceId}`,
	payload: { space_id: spaceId, starred },
});

const channel = (id: string, starred?: boolean) => ({
	id,
	name: id.slice(4),
	topic: "",
	created_by: anna,
	created_at: "2026-12-01T10:00:00Z",
	member_count: 1,
	is_member: true,
	...(starred === undefined ? {} : { starred }),
});

const bootstrap = (channels: HubBootstrap["channels"]): HubBootstrap => ({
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
	channels,
	seq: 1,
	inbox_pending: 0,
	connected_services: [],
});

const root = (state: ReturnType<typeof starsReducer>) => ({ stars: state });
const start = () =>
	starsReducer(
		undefined,
		bootstrapReceived(
			bootstrap([channel("spc_dev", true), channel("spc_ops", false), channel("spc_web")]),
		),
	);

describe("the stars projection", () => {
	it("starts from the starred channels of the bootstrap", () => {
		expect(selectStarred(root(start()))).toEqual(["spc_dev"]);
	});

	it("takes the stars of the channels list and of the conversations list from the hub", () => {
		let state = starsReducer(
			start(),
			channelsLoaded([
				{ id: "spc_ops", name: "ops", topic: "", isMember: true, memberCount: 1, starred: true },
			]),
		);
		expect(selectStarsReady(root(state))).toBe(false);

		state = starsReducer(
			state,
			starsSeeded([
				{ spaceId: "spc_dm_1", starred: true },
				{ spaceId: "spc_dm_2", starred: false },
			]),
		);

		expect(selectStarred(root(state))).toEqual(["spc_dev", "spc_ops", "spc_dm_1"]);
		expect(selectStarsReady(root(state))).toBe(true);
	});

	it("space.star_set stars and unstars, idempotently", () => {
		let state = starsReducer(
			start(),
			eventsReceived([starEvent("spc_ops", true), starEvent("spc_ops", true)]),
		);
		expect(selectStarred(root(state))).toEqual(["spc_dev", "spc_ops"]);

		state = starsReducer(
			state,
			eventsReceived([starEvent("spc_dev", false), starEvent("spc_dev", false)]),
		);
		expect(selectStarred(root(state))).toEqual(["spc_ops"]);
	});

	it("takes only your own stars from the stream", () => {
		const agent = {
			type: "agent",
			id: "agt_anna",
			handle: "anna/agent",
			display_name: "Anna's agent",
		} as const;
		const state = starsReducer(start(), eventsReceived([starEvent("spc_ops", true, agent)]));

		expect(selectStarred(root(state))).toEqual(["spc_dev"]);
	});

	it("shows a star at once (starSet), and the event that settles it changes nothing more", () => {
		let state = starsReducer(start(), starSet({ spaceId: "spc_ops", starred: true }));
		expect(selectStarred(root(state))).toEqual(["spc_dev", "spc_ops"]);

		state = starsReducer(state, eventsReceived([starEvent("spc_ops", true)]));
		expect(selectStarred(root(state))).toEqual(["spc_dev", "spc_ops"]);
	});

	it("a refused star is taken back by its settler", () => {
		const command = {
			type: "set_channel_star",
			kind: "remote",
			meta: {},
			payload: { spaceId: "spc_ops", starred: true },
		} as const;
		const shown = starsReducer(start(), starSet(command.payload));

		const refused = starSettlers.set_channel_star?.(command, {
			ok: false,
			failure: { code: "x", title: "no" },
		});
		const accepted = starSettlers.set_channel_star?.(command, { ok: true, value: undefined });

		expect(accepted).toBeNull();
		expect(selectStarred(root(starsReducer(shown, refused ?? { type: "none" })))).toEqual([
			"spc_dev",
		]);
	});

	it("forgets everything on sign-out", () => {
		expect(selectStarred(root(starsReducer(start(), signedOut())))).toEqual([]);
	});
});
