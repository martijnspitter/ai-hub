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
	connected_services: [],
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
			{ id: "spc_1", name: "dev", topic: "", isMember: false, memberCount: 0 },
			{ id: "spc_2", name: "web-app", topic: "The web app", isMember: false, memberCount: 0 },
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
				{
					id: "spc_dev",
					name: "dev",
					topic: "Building the hub with the hub",
					isMember: true,
					memberCount: 3,
				},
				{ id: "spc_web", name: "web-app", topic: "", isMember: false, memberCount: 2 },
			]),
		);
		state = channelsReducer(
			state,
			channelThreadsLoaded({
				channel: {
					id: "spc_random",
					name: "random",
					topic: "Anything",
					isMember: false,
					memberCount: 1,
				},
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
			isMember: false,
			memberCount: 1,
		});
		expect(selectChannelByName({ channels: state }, "nope")).toBeNull();
	});

	it("tracks your membership and the member count from space.member_* events", () => {
		const joined = (actor: string, space = "spc_dev") =>
			event("space.member_joined", { space_id: space, actor_id: actor });
		let state = channelsReducer(undefined, bootstrapReceived(bootstrap));
		state = channelsReducer(state, eventsReceived([created("spc_ops", "ops")]));
		expect(selectChannelByName({ channels: state }, "ops")).toMatchObject({
			isMember: false,
			memberCount: 0,
		});

		state = channelsReducer(state, eventsReceived([joined("usr_bob", "spc_ops")]));
		expect(selectChannelByName({ channels: state }, "ops")).toMatchObject({
			isMember: false,
			memberCount: 1,
		});

		state = channelsReducer(state, eventsReceived([joined("usr_anna", "spc_ops")]));
		expect(selectChannelByName({ channels: state }, "ops")).toMatchObject({
			isMember: true,
			memberCount: 2,
		});

		state = channelsReducer(
			state,
			eventsReceived([event("space.member_left", { space_id: "spc_ops", actor_id: "usr_anna" })]),
		);
		expect(selectChannelByName({ channels: state }, "ops")).toMatchObject({
			isMember: false,
			memberCount: 1,
		});
	});

	it("keeps what it knows when channel.created arrives again", () => {
		let state = channelsReducer(undefined, bootstrapReceived(bootstrap));
		state = channelsReducer(state, eventsReceived([created("spc_dev", "dev")]));

		expect(selectChannelByName({ channels: state }, "dev")).toMatchObject({
			isMember: true,
			memberCount: 3,
		});
	});

	it("forgets everything on sign-out", () => {
		const state = channelsReducer(
			channelsReducer(undefined, bootstrapReceived(bootstrap)),
			signedOut(),
		);

		expect(selectChannels({ channels: state })).toEqual([]);
	});
	it("follows a channel's repo: set at creation, changed by a member, cleared", () => {
		const repoSet = (repo?: string) =>
			event("channel.repo_set", {
				space_id: "spc_1",
				set_by: "usr_anna",
				...(repo ? { repo } : {}),
			});
		let state = channelsReducer(
			undefined,
			eventsReceived([
				event("channel.created", {
					space_id: "spc_1",
					name: "web",
					created_by: "usr_anna",
					repo: "github.com/acme/web-app",
				}),
			]),
		);
		expect(selectChannelByName({ channels: state }, "web")?.repo).toBe("github.com/acme/web-app");
		state = channelsReducer(state, eventsReceived([repoSet("github.com/acme/api")]));
		expect(selectChannelByName({ channels: state }, "web")?.repo).toBe("github.com/acme/api");
		state = channelsReducer(state, eventsReceived([repoSet()]));
		expect(selectChannelByName({ channels: state }, "web")?.repo).toBeUndefined();
	});

	it("a channel's mute and follow setting comes with the bootstrap and changes with your own events", () => {
		const notify = (actorId: string, mode: string) =>
			event("space.notify_set", { actor_id: actorId, space_id: "spc_dev", mode });
		const seeded = channelsReducer(
			undefined,
			bootstrapReceived({
				...bootstrap,
				channels: [{ ...bootstrap.channels[0], notify: "muted" }] as HubBootstrap["channels"],
			}),
		);
		expect(selectChannels({ channels: seeded })[0]?.notify).toBe("muted");

		const followed = channelsReducer(seeded, eventsReceived([notify("usr_anna", "following")]));
		expect(selectChannels({ channels: followed })[0]?.notify).toBe("following");

		// Your agent's setting is separate (ADR-0027).
		const agents = channelsReducer(followed, eventsReceived([notify("agt_anna", "muted")]));
		expect(selectChannels({ channels: agents })[0]?.notify).toBe("following");
	});

	it("reads a repo an admin removed as removed, and back when it is added again (#617)", () => {
		const repoEvent = (type: "repo.added" | "repo.removed", remote: string) =>
			type === "repo.added"
				? event(type, {
						repo_id: "repo_1",
						remote,
						name: "Web app",
						default_branch: "main",
						added_by: "usr_anna",
					})
				: event(type, { repo_id: "repo_1", remote, removed_by: "usr_anna" });
		const web = "github.com/acme/web-app";
		let state = channelsReducer(
			undefined,
			eventsReceived([
				event("channel.created", {
					space_id: "spc_1",
					name: "web",
					created_by: "usr_anna",
					repo: web,
				}),
				event("channel.created", {
					space_id: "spc_2",
					name: "api",
					created_by: "usr_anna",
					repo: "github.com/acme/api",
				}),
			]),
		);
		state = channelsReducer(state, eventsReceived([repoEvent("repo.removed", web)]));
		expect(selectChannelByName({ channels: state }, "web")?.repoRemoved).toBe(true);
		expect(selectChannelByName({ channels: state }, "api")?.repoRemoved).toBeUndefined();
		state = channelsReducer(
			state,
			eventsReceived([
				event("channel.repo_set", { space_id: "spc_1", set_by: "usr_anna", repo: web }),
			]),
		);
		expect(selectChannelByName({ channels: state }, "web")?.repoRemoved).toBeUndefined();
		state = channelsReducer(state, eventsReceived([repoEvent("repo.removed", web)]));
		state = channelsReducer(state, eventsReceived([repoEvent("repo.added", web)]));
		expect(selectChannelByName({ channels: state }, "web")?.repoRemoved).toBeUndefined();
	});

	it("takes repo_removed from the bootstrap", () => {
		const seeded = channelsReducer(
			undefined,
			bootstrapReceived({
				...bootstrap,
				channels: [
					{ ...bootstrap.channels[0], repo: "github.com/acme/web-app", repo_removed: true },
				] as HubBootstrap["channels"],
			}),
		);
		expect(selectChannels({ channels: seeded })[0]?.repoRemoved).toBe(true);
	});
});
