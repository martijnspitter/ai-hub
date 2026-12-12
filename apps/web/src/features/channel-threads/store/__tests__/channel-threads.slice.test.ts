import { configureStore } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import { channelsFeature, sidebarThreadsLoaded, type ThreadSummary } from "@/features/channels";
import {
	type ChannelThreadsRootState,
	channelThreadsReducer,
	selectChannelThreadsLoaded,
	selectHasUnknownListedThread,
	selectShownThreads,
} from "../channel-threads.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const annasAgent = {
	type: "agent",
	id: "agt_anna",
	handle: "anna/agent",
	display_name: "Anna's agent",
} as const;
const bob = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" } as const;

const asAnna = bootstrapReceived({
	me: { user: anna, agent: annasAgent, acting_as: anna },
	channels: [],
	seq: 1,
	inbox_pending: 0,
	connected_services: [],
} as unknown as HubBootstrap);

function thread(id: string, at: string, channelId = "spc_dev"): ThreadSummary {
	return {
		id,
		channelId,
		root: {
			id,
			threadId: id,
			channelId,
			author: bob,
			body: id,
			via: null,
			createdAt: at,
			version: 1,
		},
		replyCount: 0,
		lastActivityAt: at,
		state: "open",
		nothingOpen: false,
	};
}

let seq = 0;
function posted(
	actor: HubEvent["actor"],
	threadId: string,
	messageId: string,
	at: string,
	mentions: string[] = [],
	spaceId = "spc_dev",
): HubEvent {
	seq++;
	return {
		seq,
		id: `evt_${seq}`,
		type: "message.posted",
		occurred_at: at,
		actor,
		subject: `thread:${threadId}`,
		payload: {
			message_id: messageId,
			thread_id: threadId,
			space_id: spaceId,
			author_id: actor.id,
			body: "Hello",
			...(mentions.length > 0 ? { mentions } : {}),
		},
	};
}

/** The slices the feature reads, in a store as the app has it (a stand-in for the UI preferences). */
function start(unfolded: string[] = ["spc_dev"]) {
	const store = configureStore({
		reducer: {
			...channelsFeature.reducers,
			channelThreads: channelThreadsReducer,
			uiPrefs: () => ({ starred: [], folded: [], unfolded }),
		},
	});
	store.dispatch(asAnna);
	return {
		get: () => store.getState() as unknown as ChannelThreadsRootState,
		dispatch: store.dispatch,
	};
}

const loadedMine = (...threads: ThreadSummary[]) =>
	sidebarThreadsLoaded({ channelId: "spc_dev", kind: "mine", threads });
const shown = (state: ChannelThreadsRootState) =>
	(selectShownThreads(state).spc_dev ?? []).map((t) => t.id);

describe("channel threads slice (#553)", () => {
	const t1 = thread("msg_1", "2026-12-01T10:00:00Z");
	const t2 = thread("msg_2", "2026-12-01T11:00:00Z");
	const t3 = thread("msg_3", "2026-12-01T12:00:00Z");

	it("shows your threads in the order the hub listed them, not the channel's latest", () => {
		const store = start();
		store.dispatch(loadedMine(t1, t3));
		store.dispatch(sidebarThreadsLoaded({ channelId: "spc_dev", kind: "mine", threads: [t1, t3] }));
		// msg_2 is the channel's latest-but-one, and not yours
		store.dispatch(eventsReceived([posted(bob, "msg_2", "msg_2", "2026-12-01T11:00:00Z")]));

		expect(shown(store.get())).toEqual(["msg_1", "msg_3"]);
		expect(selectChannelThreadsLoaded(store.get(), "spc_dev")).toBe(true);
	});

	it("falls back to the channel's most active threads while you are in none, and they follow events by themselves", () => {
		const store = start();
		store.dispatch(
			sidebarThreadsLoaded({ channelId: "spc_dev", kind: "active", threads: [t3, t2, t1] }),
		);
		expect(shown(store.get())).toEqual(["msg_3", "msg_2", "msg_1"]);

		store.dispatch(eventsReceived([posted(bob, "msg_1", "msg_r", "2026-12-01T13:00:00Z")]));

		expect(shown(store.get())).toEqual(["msg_1", "msg_3", "msg_2"]);
	});

	it("a reply of yours moves the thread to the front", () => {
		const store = start();
		store.dispatch(loadedMine(t3, t2, t1));

		store.dispatch(eventsReceived([posted(anna, "msg_1", "msg_r", "2026-12-01T13:00:00Z")]));

		expect(shown(store.get())).toEqual(["msg_1", "msg_3", "msg_2"]);
	});

	it("so does a reply of your agent", () => {
		const store = start();
		store.dispatch(loadedMine(t3, t2, t1));

		store.dispatch(eventsReceived([posted(annasAgent, "msg_2", "msg_r", "2026-12-01T13:00:00Z")]));

		expect(shown(store.get())).toEqual(["msg_2", "msg_3", "msg_1"]);
	});

	it("so does a reply that mentions you or your agent; one that mentions someone else does not", () => {
		const store = start();
		store.dispatch(loadedMine(t3, t2, t1));

		store.dispatch(
			eventsReceived([posted(bob, "msg_1", "msg_a", "2026-12-01T13:00:00Z", ["usr_carol"])]),
		);
		expect(shown(store.get())).toEqual(["msg_3", "msg_2", "msg_1"]);

		store.dispatch(
			eventsReceived([posted(bob, "msg_1", "msg_b", "2026-12-01T13:01:00Z", ["agt_anna"])]),
		);
		expect(shown(store.get())).toEqual(["msg_1", "msg_3", "msg_2"]);
	});

	it("a thread you just started appears at once, and replaces the fallback", () => {
		const store = start();
		store.dispatch(
			sidebarThreadsLoaded({ channelId: "spc_dev", kind: "active", threads: [t3, t2, t1] }),
		);

		store.dispatch(eventsReceived([posted(anna, "msg_new", "msg_new", "2026-12-01T14:00:00Z")]));

		expect(shown(store.get())).toEqual(["msg_new"]);
	});

	it("a thread you never loaded is listed and asks for the list to be read again", () => {
		const store = start();
		store.dispatch(loadedMine(t3));

		store.dispatch(eventsReceived([posted(anna, "msg_old", "msg_r", "2026-12-01T14:00:00Z")]));

		expect(selectHasUnknownListedThread(store.get(), "spc_dev")).toBe(true);
		expect(shown(store.get())).toEqual(["msg_3"]);
	});

	it("an archived thread leaves", () => {
		const store = start();
		store.dispatch(loadedMine(t3, t2));
		seq++;
		store.dispatch(
			eventsReceived([
				{
					seq,
					id: `evt_${seq}`,
					type: "thread.archived",
					occurred_at: "2026-12-01T15:00:00Z",
					actor: bob,
					subject: "thread:msg_3",
					payload: { thread_id: "msg_3" },
				} as HubEvent,
			]),
		);

		expect(shown(store.get())).toEqual(["msg_2"]);
	});

	it("the Starred copy of a channel unfolds on its own key, and shows the channel's threads (#682)", () => {
		const store = start(["starred:spc_dev"]);
		store.dispatch(loadedMine(t1));

		expect(shown(store.get())).toEqual(["msg_1"]);
	});

	it("ignores a channel the sidebar never loaded, and a folded one shows nothing", () => {
		const store = start([]);
		store.dispatch(loadedMine(t1));
		store.dispatch(
			eventsReceived([posted(anna, "msg_x", "msg_x", "2026-12-01T14:00:00Z", [], "spc_ops")]),
		);

		expect(selectShownThreads(store.get())).toEqual({});
		expect(selectChannelThreadsLoaded(store.get(), "spc_ops")).toBe(false);
	});

	it("forgets everything when signed out", () => {
		const store = start();
		store.dispatch(loadedMine(t1));
		store.dispatch(signedOut());

		expect(selectChannelThreadsLoaded(store.get(), "spc_dev")).toBe(false);
	});
});
