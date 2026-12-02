import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import {
	conversationsReducer,
	selectActors,
	selectConversations,
	selectSelfConversation,
} from "../conversations.slice";
import { conversationsLoaded } from "../snapshots";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const agent = {
	type: "agent",
	id: "agt_anna",
	handle: "anna/agent",
	display_name: "Anna's agent",
} as const;
const bob = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" } as const;

const bootstrap: HubBootstrap = {
	me: {
		user: { ...anna, email: "anna@acme.test", role: "admin", created_at: "2026-12-01T10:00:00Z" },
		agent: { ...agent, kind: "personal", created_at: "2026-12-01T10:00:00Z" },
		acting_as: anna,
	},
	channels: [],
	seq: 0,
	inbox_pending: 0,
};

let seq = 0;
function event(
	type: string,
	payload: HubEvent["payload"],
	at: string,
	actor: HubEvent["actor"] = anna,
): HubEvent {
	seq++;
	return { seq, id: `evt_${seq}`, type, occurred_at: at, actor, subject: "space:x", payload };
}

const root = (state: ReturnType<typeof conversationsReducer>) => ({ conversations: state });

describe("conversations slice", () => {
	it("projects created conversations, added participants and activity, latest first", () => {
		let state = conversationsReducer(undefined, bootstrapReceived(bootstrap));
		state = conversationsReducer(
			state,
			eventsReceived([
				event(
					"direct_conversation.created",
					{ space_id: "spc_self", participants: ["agt_anna", "usr_anna"], created_by: "usr_anna" },
					"2026-12-01T10:00:00Z",
				),
				event(
					"direct_conversation.created",
					{ space_id: "spc_bob", participants: ["usr_anna", "usr_bob"], created_by: "usr_bob" },
					"2026-12-01T10:01:00Z",
					bob,
				),
				event(
					"message.posted",
					{ message_id: "msg_1", thread_id: "msg_1", space_id: "spc_self", body: "Hi" },
					"2026-12-01T10:02:00Z",
				),
				event(
					"direct_conversation.participant_added",
					{ space_id: "spc_bob", actor_id: "agt_anna", added_by: "usr_bob" },
					"2026-12-01T10:03:00Z",
					bob,
				),
			]),
		);

		expect(selectConversations(root(state)).map((c) => c.id)).toEqual(["spc_self", "spc_bob"]);
		expect(selectConversations(root(state))[1]?.participantIds).toEqual([
			"usr_anna",
			"usr_bob",
			"agt_anna",
		]);
		expect(selectSelfConversation(root(state))?.id).toBe("spc_self");
		expect(selectActors(root(state)).usr_bob).toEqual(bob);
	});

	it("merges a snapshot without losing newer activity, then forgets everything on sign-out", () => {
		let state = conversationsReducer(undefined, bootstrapReceived(bootstrap));
		state = conversationsReducer(
			state,
			eventsReceived([
				event(
					"direct_conversation.created",
					{ space_id: "spc_bob", participants: ["usr_anna", "usr_bob"], created_by: "usr_bob" },
					"2026-12-01T10:00:00Z",
				),
				event(
					"message.posted",
					{ message_id: "msg_2", thread_id: "msg_2", space_id: "spc_bob", body: "Later" },
					"2026-12-01T11:00:00Z",
				),
			]),
		);
		state = conversationsReducer(
			state,
			conversationsLoaded([
				{
					conversation: {
						id: "spc_bob",
						participantIds: ["usr_anna", "usr_bob"],
						createdAt: "2026-12-01T10:00:00Z",
						lastActivityAt: "2026-12-01T10:30:00Z",
					},
					participants: [anna, bob],
				},
			]),
		);

		expect(selectConversations(root(state))[0]?.lastActivityAt).toBe("2026-12-01T11:00:00Z");
		expect(conversationsReducer(state, signedOut()).loaded).toBe(false);
		expect(selectConversations(root(conversationsReducer(state, signedOut())))).toEqual([]);
	});
});
