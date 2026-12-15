import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { Message } from "../../types/channel.types";
import { messagesReducer, selectThreadMessages } from "../messages.slice";
import { threadLoaded } from "../snapshots";

const bob = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" } as const;

function message(id: string, at: string, body = "Hi"): Message {
	return {
		id,
		threadId: "msg_root",
		channelId: "spc_dev",
		author: bob,
		body,
		via: null,
		createdAt: at,
		version: 1,
	};
}

let seq = 0;
function posted(id: string, threadId: string, at: string, body: string): HubEvent {
	seq++;
	return {
		seq,
		id: `evt_${seq}`,
		type: "message.posted",
		occurred_at: at,
		actor: bob,
		subject: `thread:${threadId}`,
		payload: { message_id: id, thread_id: threadId, space_id: "spc_dev", author_id: bob.id, body },
	};
}

const root = message("msg_root", "2026-12-01T10:00:00Z", "Root");
const loaded = (...messages: Message[]) =>
	threadLoaded({
		thread: {
			id: "msg_root",
			channelId: "spc_dev",
			root,
			replyCount: messages.length - 1,
			lastActivityAt: "2026-12-01T10:05:00Z",
			state: "open",
			nothingOpen: false,
		},
		messages,
	});

const inThread = (state: ReturnType<typeof messagesReducer>, threadId = "msg_root") =>
	selectThreadMessages({ messages: state }, threadId).map((m) => m.body);

describe("messages slice", () => {
	it("seeds a thread from get_thread and appends message.posted replies, oldest first", () => {
		let state = messagesReducer(
			undefined,
			loaded(root, message("msg_1", "2026-12-01T10:05:00Z", "First reply")),
		);
		state = messagesReducer(
			state,
			eventsReceived([
				posted("msg_2", "msg_root", "2026-12-01T10:06:00Z", "Live reply"),
				posted("msg_other", "msg_elsewhere", "2026-12-01T10:07:00Z", "Elsewhere"),
			]),
		);

		expect(inThread(state)).toEqual(["Root", "First reply", "Live reply"]);
		expect(inThread(state, "msg_elsewhere")).toEqual(["Elsewhere"]);
	});

	it("keeps a message that arrived before an older snapshot, and never duplicates", () => {
		let state = messagesReducer(
			undefined,
			eventsReceived([posted("msg_2", "msg_root", "2026-12-01T10:06:00Z", "Live reply")]),
		);
		state = messagesReducer(state, loaded(root));
		state = messagesReducer(
			state,
			eventsReceived([posted("msg_2", "msg_root", "2026-12-01T10:06:00Z", "Live reply")]),
		);

		expect(inThread(state)).toEqual(["Root", "Live reply"]);
	});

	it("turns a message.deleted message into its tombstone, which an older snapshot doesn't bring back", () => {
		const deletion: HubEvent = {
			seq: ++seq,
			id: `evt_${seq}`,
			type: "message.deleted",
			occurred_at: "2026-12-01T10:07:00Z",
			actor: bob,
			subject: "thread:msg_root",
			payload: {
				message_id: "msg_1",
				thread_id: "msg_root",
				space_id: "spc_dev",
				author_id: bob.id,
			},
		};
		const reply: Message = {
			...message("msg_1", "2026-12-01T10:05:00Z", "Posted by mistake"),
			cards: [{ type: "facts", version: 1, data: { rows: [{ label: "PR", value: "#42" }] } }],
		};
		let state = messagesReducer(undefined, loaded(root, reply));
		state = messagesReducer(state, eventsReceived([deletion]));
		state = messagesReducer(state, loaded(root, reply));

		expect(inThread(state)).toEqual(["Root", ""]);
		expect(selectThreadMessages({ messages: state }, "msg_root")[1]?.cards).toBeUndefined();
		expect(selectThreadMessages({ messages: state }, "msg_root")[1]?.deleted).toEqual({
			at: "2026-12-01T10:07:00Z",
			by: bob,
		});
	});

	it("edits a message in place on message.edited; an older edit or snapshot doesn't bring back the old version", () => {
		const edit = (version: number, body: string, cards?: unknown[]): HubEvent => ({
			seq: ++seq,
			id: `evt_${seq}`,
			type: "message.edited",
			occurred_at: `2026-12-01T10:1${version}:00Z`,
			actor: bob,
			subject: "thread:msg_root",
			payload: {
				message_id: "msg_1",
				thread_id: "msg_root",
				space_id: "spc_dev",
				author_id: bob.id,
				body,
				...(cards ? { cards } : {}),
				version,
			},
		});
		const status = [{ type: "status", version: 1, data: { title: "#87", state: "working" } }];
		const reply: Message = {
			...message("msg_1", "2026-12-01T10:05:00Z", "Working"),
			cards: status,
		};
		let state = messagesReducer(undefined, loaded(root, reply));
		const done = [{ type: "status", version: 1, data: { title: "#87", state: "done" } }];
		state = messagesReducer(state, eventsReceived([edit(2, "Done", done)]));
		state = messagesReducer(state, eventsReceived([edit(2, "Done", done)])); // delivered twice
		state = messagesReducer(state, loaded(root, reply)); // an older snapshot

		const edited = selectThreadMessages({ messages: state }, "msg_root")[1];
		expect(edited).toMatchObject({
			body: "Done",
			cards: done,
			version: 2,
			editedAt: "2026-12-01T10:12:00Z",
		});

		state = messagesReducer(state, eventsReceived([edit(3, "Done, no card")]));
		expect(selectThreadMessages({ messages: state }, "msg_root")[1]).toMatchObject({
			body: "Done, no card",
			version: 3,
		});
		expect(selectThreadMessages({ messages: state }, "msg_root")[1]?.cards).toBeUndefined();

		// An edit of a message no snapshot or event brought is left to the snapshot that will.
		expect(inThread(messagesReducer(undefined, eventsReceived([edit(2, "Done")])))).toEqual([]);
	});

	it("updates the hub's card in place on message.card_updated, without marking the message edited (#90)", () => {
		const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
		const approval = (state: string) => [
			{ type: "approval", version: 1, data: { ask_id: "ask_1", kind: "approve", state } },
		];
		const update = (version: number): HubEvent => ({
			seq: ++seq,
			id: `evt_${seq}`,
			type: "message.card_updated",
			occurred_at: "2026-12-01T10:20:00Z",
			actor: anna,
			subject: "thread:msg_root",
			payload: {
				message_id: "msg_1",
				thread_id: "msg_root",
				space_id: "spc_dev",
				author_id: bob.id,
				cards: approval("answered"),
				version,
			},
		});
		const question: Message = {
			...message("msg_1", "2026-12-01T10:05:00Z", "May I deploy?"),
			cards: approval("open"),
		};
		let state = messagesReducer(undefined, loaded(root, question));
		state = messagesReducer(state, eventsReceived([update(2)]));
		state = messagesReducer(state, loaded(root, question)); // an older snapshot

		const updated = selectThreadMessages({ messages: state }, "msg_root")[1];
		expect(updated).toMatchObject({
			body: "May I deploy?",
			cards: approval("answered"),
			version: 2,
		});
		expect(updated?.editedAt).toBeUndefined();
	});

	it("forgets everything on sign-out", () => {
		expect(
			inThread(messagesReducer(messagesReducer(undefined, loaded(root)), signedOut())),
		).toEqual([]);
	});

	it("keeps the cards a message.posted event carries (ADR-0026)", () => {
		const cards = [{ type: "facts", version: 1, data: { rows: [{ label: "PR", value: "#42" }] } }];
		const event = posted("msg_2", "msg_root", "2026-12-01T10:06:00Z", "PR is up");
		const state = messagesReducer(
			messagesReducer(undefined, loaded(root)),
			eventsReceived([{ ...event, payload: { ...event.payload, cards } }]),
		);
		const [, reply] = selectThreadMessages({ messages: state }, "msg_root");
		expect(reply?.cards).toEqual(cards);
		expect(selectThreadMessages({ messages: state }, "msg_root")[0]?.cards).toBeUndefined();
	});

	it("keeps when a message the hub posted late was scheduled for (#309), and nothing for one on time", () => {
		const event = posted("msg_2", "msg_root", "2026-12-01T10:06:00Z", "Scheduled");
		const state = messagesReducer(
			messagesReducer(undefined, loaded(root)),
			eventsReceived([
				{
					...event,
					payload: {
						...event.payload,
						scheduled_id: "sch_1",
						scheduled_for: "2026-12-01T10:00:00Z",
					},
				},
				posted("msg_3", "msg_root", "2026-12-01T10:07:00Z", "On time"),
			]),
		);
		const [, late, onTime] = selectThreadMessages({ messages: state }, "msg_root");
		expect(late?.scheduledFor).toBe("2026-12-01T10:00:00Z");
		expect(onTime).not.toHaveProperty("scheduledFor");
	});
});

describe("reactions (#359)", () => {
	const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
	let n = 100;
	const reaction = (type: string, actor: typeof bob | typeof anna, emoji: string): HubEvent => {
		n++;
		return {
			seq: n,
			id: `evt_${n}`,
			type,
			occurred_at: "2026-12-01T10:06:00Z",
			actor,
			subject: "thread:msg_root",
			payload: { message_id: "msg_1", thread_id: "msg_root", space_id: "spc_dev", emoji },
		};
	};
	const seeded = () =>
		messagesReducer(undefined, loaded(root, message("msg_1", "2026-12-01T10:05:00Z")));
	const reactionsOf = (state: ReturnType<typeof messagesReducer>) =>
		selectThreadMessages({ messages: state }, "msg_root").find((m) => m.id === "msg_1")?.reactions;

	it("adds who reacted with what, in the order each emoji was first used, once per actor", () => {
		const state = messagesReducer(
			seeded(),
			eventsReceived([
				reaction("reaction.added", bob, "👍"),
				reaction("reaction.added", anna, "👀"),
				reaction("reaction.added", anna, "👍"),
				reaction("reaction.added", anna, "👍"),
			]),
		);
		expect(reactionsOf(state)).toEqual([
			{ emoji: "👍", actors: [bob, anna] },
			{ emoji: "👀", actors: [anna] },
		]);
	});

	it("takes a reaction back and drops an emoji nobody has any more", () => {
		const state = messagesReducer(
			seeded(),
			eventsReceived([
				reaction("reaction.added", bob, "👍"),
				reaction("reaction.added", anna, "👍"),
				reaction("reaction.removed", bob, "👍"),
				reaction("reaction.removed", bob, "👍"),
			]),
		);
		expect(reactionsOf(state)).toEqual([{ emoji: "👍", actors: [anna] }]);
		const none = messagesReducer(state, eventsReceived([reaction("reaction.removed", anna, "👍")]));
		expect(reactionsOf(none)).toBeUndefined();
	});

	it("ignores a reaction to a message it doesn't know", () => {
		const state = messagesReducer(
			undefined,
			eventsReceived([reaction("reaction.added", bob, "👍")]),
		);
		expect(state.ids).toHaveLength(0);
	});

	it("keeps the reactions events brought when an older snapshot of the thread lands", () => {
		const state = messagesReducer(
			seeded(),
			eventsReceived([reaction("reaction.added", bob, "👍")]),
		);
		const again = messagesReducer(state, loaded(root, message("msg_1", "2026-12-01T10:05:00Z")));
		expect(reactionsOf(again)).toEqual([{ emoji: "👍", actors: [bob] }]);
	});

	it("a tombstone has no reactions", () => {
		const state = messagesReducer(
			seeded(),
			eventsReceived([
				reaction("reaction.added", bob, "👍"),
				{
					...reaction("message.deleted", bob, "👍"),
					payload: {
						message_id: "msg_1",
						thread_id: "msg_root",
						space_id: "spc_dev",
						author_id: bob.id,
					},
				},
				reaction("reaction.added", anna, "✅"),
			]),
		);
		expect(reactionsOf(state)).toBeUndefined();
	});

	describe("answers (#341)", () => {
		const answering: Message = {
			...message("msg_a", "2026-12-01T10:06:00Z", "**B** (answer to ask_1)"),
			answers: {
				askId: "ask_1",
				questionMessageId: "msg_q",
				question: "Which database?",
				kind: "choice",
				answer: "b",
				answerLabel: "B",
			},
		};
		const deleted = (id: string): HubEvent => ({
			seq: ++seq,
			id: `evt_${seq}`,
			type: "message.deleted",
			occurred_at: "2026-12-01T10:07:00Z",
			actor: bob,
			subject: "thread:msg_root",
			payload: { message_id: id, thread_id: "msg_root", space_id: "spc_dev" },
		});

		it("a posted answer carries its ask, with the question the event kept apart", () => {
			const event = posted("msg_a", "msg_root", "2026-12-01T10:06:00Z", "**B** (answer to ask_1)");
			const state = messagesReducer(
				messagesReducer(undefined, loaded(root)),
				eventsReceived([
					{
						...event,
						payload: {
							...(event.payload as object),
							answers: {
								ask_id: "ask_1",
								question_message_id: "msg_q",
								question: "",
								kind: "choice",
								answer: "b",
								answer_label: "B",
							},
							answers_question: "Which database?",
						},
					},
				]),
			);
			expect(selectThreadMessages({ messages: state }, "msg_root").at(-1)?.answers).toEqual(
				answering.answers,
			);
		});

		it("deleting the question empties it on the answer; the answer stays", () => {
			let state = messagesReducer(undefined, loaded(root, answering));
			state = messagesReducer(state, eventsReceived([deleted("msg_q")]));
			const answer = selectThreadMessages({ messages: state }, "msg_root").find(
				(m) => m.id === "msg_a",
			);
			expect(answer?.answers).toMatchObject({ question: "", answerLabel: "B" });
			expect(answer?.deleted).toBeUndefined();
		});

		it("deleting the answer drops what it said about the question", () => {
			let state = messagesReducer(undefined, loaded(root, answering));
			state = messagesReducer(state, eventsReceived([deleted("msg_a")]));
			const answer = selectThreadMessages({ messages: state }, "msg_root").find(
				(m) => m.id === "msg_a",
			);
			expect(answer?.answers).toBeUndefined();
		});
	});
});

describe("messages slice names (#402)", () => {
	const rename = (type: string, payload: Record<string, unknown>): HubEvent => ({
		seq: 900,
		id: "evt_900",
		type,
		occurred_at: "2026-12-01T10:09:00Z",
		actor: bob,
		subject: "x",
		payload,
	});
	const annasAgent = {
		type: "agent",
		id: "agt_anna",
		handle: "anna/agent",
		display_name: "Anna's agent",
		on_behalf_of: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
	} as const;
	const byAgent: Message = {
		...message("msg_agent", "2026-12-01T10:01:00Z", "By the agent"),
		author: annasAgent,
		reactions: [{ emoji: "👍", actors: [bob, annasAgent] }],
	};
	const authors = (state: ReturnType<typeof messagesReducer>) =>
		selectThreadMessages({ messages: state }, "msg_root").map((m) => m.author.display_name);

	it("renames a person in their messages and reactions, and the derived agent name with them", () => {
		let state = messagesReducer(undefined, loaded(root, byAgent));
		state = messagesReducer(
			state,
			eventsReceived([
				rename("user.profile_updated", { user_id: "usr_anna", display_name: "Chris" }),
			]),
		);
		const agentMessage = selectThreadMessages({ messages: state }, "msg_root")[1];
		expect(agentMessage?.author).toMatchObject({
			display_name: "Chris' agent",
			on_behalf_of: { display_name: "Chris" },
		});
		expect(agentMessage?.reactions?.[0]?.actors.map((a) => a.display_name)).toEqual([
			"Bob",
			"Chris' agent",
		]);
		expect(authors(state)[0]).toBe("Bob");
	});

	it("names an agent from agent.profile_updated", () => {
		const state = messagesReducer(
			messagesReducer(undefined, loaded(root, byAgent)),
			eventsReceived([
				rename("agent.profile_updated", {
					agent_id: "agt_anna",
					display_name: "Ziggy",
					name: "Ziggy",
				}),
			]),
		);
		expect(authors(state)).toEqual(["Bob", "Ziggy"]);
	});
});
