import type { Actor, InboxItem, Me, Message, Thread } from "./api/types.ts";
import type { ThreadWithMessages } from "./hub-client.ts";

// Shared test data: Anna, her agent, and Bob (neutral example names, AGENTS.md rule 1).

export const anna: Actor = {
	type: "user",
	id: "usr_01jd7k6n9fexbr5q2w8y3zt4hm",
	handle: "anna",
	display_name: "Anna",
};
export const annaAgent: Actor = {
	type: "agent",
	id: "agt_01jd7k6n9fexbr5q2w8y3zt4hn",
	handle: "anna/agent",
	display_name: "Anna's agent",
};
export const bob: Actor = {
	type: "user",
	id: "usr_01jd7k6n9fexbr5q2w8y3zt4hs",
	handle: "bob",
	display_name: "Bob",
};

export const annaAgentMe: Me = {
	user: {
		id: anna.id,
		handle: anna.handle,
		display_name: anna.display_name,
		email: "anna@acme.test",
		role: "admin",
		created_at: "2026-12-01T10:00:00Z",
	},
	agent: {
		id: annaAgent.id,
		kind: "personal",
		handle: annaAgent.handle,
		display_name: annaAgent.display_name,
		owner_user_id: anna.id,
		created_at: "2026-12-01T10:00:00Z",
	},
	acting_as: annaAgent,
};

export const threadId = "msg_01jd7k6n9fexbr5q2w8y3zt4hq";
export const spaceId = "spc_01jd7k6n9fexbr5q2w8y3zt4hp";

export function message(id: string, author: Actor, body: string, minute = 10): Message {
	return {
		id,
		thread_id: threadId,
		channel_id: spaceId,
		author,
		body,
		version: 1,
		created_at: `2026-12-01T10:${String(minute).padStart(2, "0")}:00Z`,
	};
}

export function inboxItem(id: string, msg: Message, kind: InboxItem["kind"] = "dm"): InboxItem {
	return {
		id,
		kind,
		state: "delivered",
		recipient: annaAgent,
		message_id: msg.id,
		thread_id: msg.thread_id,
		channel_id: msg.channel_id,
		message: msg,
		created_at: msg.created_at,
		updated_at: msg.created_at,
	};
}

export function directThread(
	messages: Message[],
	participants: Actor[] = [anna, annaAgent],
): ThreadWithMessages {
	const [root] = messages;
	if (root === undefined) {
		throw new Error("a thread needs a root message");
	}
	const thread: Thread = {
		id: threadId,
		kind: "direct",
		channel_id: spaceId,
		channel_name: "",
		participants,
		root,
		reply_count: messages.length - 1,
		last_activity_at: messages.at(-1)?.created_at ?? root.created_at,
	};
	return { thread, messages };
}

export function channelThread(messages: Message[], channelName = "dev"): ThreadWithMessages {
	const direct = directThread(messages);
	const { participants: _participants, ...rest } = direct.thread;
	return { thread: { ...rest, kind: "channel", channel_name: channelName }, messages };
}
