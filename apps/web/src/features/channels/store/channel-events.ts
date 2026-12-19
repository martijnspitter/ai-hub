import type { HubEventOf } from "@/core/store/events";
import { type NameChange, renamedActor } from "@/shared/lib/actor-names";
import type { Message, MessageAnswers, MessageDeletion, Reaction } from "../types/channel.types";

export const CHANNEL_CREATED = "channel.created";
export const CHANNEL_REPO_SET = "channel.repo_set";
export const REPO_ADDED = "repo.added";
export const REPO_REMOVED = "repo.removed";
export const MEMBER_JOINED = "space.member_joined";
export const MEMBER_LEFT = "space.member_left";
export const MESSAGE_POSTED = "message.posted";
export const MESSAGE_DELETED = "message.deleted";
export const MESSAGE_EDITED = "message.edited";
export const MESSAGE_CARD_UPDATED = "message.card_updated";
export const REACTION_ADDED = "reaction.added";
export const REACTION_REMOVED = "reaction.removed";
export const SPACE_NOTIFY_SET = "space.notify_set";
export const THREAD_NOTIFY_SET = "thread.notify_set";
export const THREAD_CLOSED = "thread.closed";
export const THREAD_REOPENED = "thread.reopened";
export const THREAD_ARCHIVED = "thread.archived";
export const THREAD_UNARCHIVED = "thread.unarchived";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const channelEventTypes = [
	CHANNEL_CREATED,
	CHANNEL_REPO_SET,
	REPO_ADDED,
	REPO_REMOVED,
	MEMBER_JOINED,
	MEMBER_LEFT,
	MESSAGE_POSTED,
	MESSAGE_EDITED,
	MESSAGE_CARD_UPDATED,
	MESSAGE_DELETED,
	REACTION_ADDED,
	REACTION_REMOVED,
	THREAD_CLOSED,
	THREAD_REOPENED,
	THREAD_ARCHIVED,
	THREAD_UNARCHIVED,
	SPACE_NOTIFY_SET,
	THREAD_NOTIFY_SET,
] as const;

/** The message a `message.posted` event describes: its actor is the author, its `via` the provenance. */
export function messageFromEvent(event: HubEventOf<typeof MESSAGE_POSTED>): Message {
	const {
		message_id,
		thread_id,
		space_id,
		body,
		mentions,
		cards,
		answers,
		answers_question,
		scheduled_for,
		anchor,
		quote,
	} = event.payload;
	const via =
		event.via &&
		(event.via.harness ||
			event.via.label ||
			event.via.repo ||
			event.via.mode ||
			event.via.session_id)
			? event.via
			: null;
	return {
		id: message_id,
		threadId: thread_id,
		channelId: space_id,
		author: event.actor,
		body,
		...(mentions?.length ? { mentions } : {}),
		...(cards?.length ? { cards } : {}),
		...(anchor ? { anchor } : {}),
		...(anchor && quote ? { quote } : {}),
		...(answers
			? {
					answers: {
						askId: answers.ask_id,
						questionMessageId: answers.question_message_id,
						question: answers_question ?? answers.question,
						kind: answers.kind === "choice" || answers.kind === "approve" ? answers.kind : "text",
						answer: answers.answer,
						answerLabel: answers.answer_label,
					},
				}
			: {}),
		via,
		createdAt: event.occurred_at,
		version: 1,
		...(scheduled_for ? { scheduledFor: scheduled_for } : {}),
	};
}

/**
 * The answer messages after the message `questionId` was deleted: what they say about the question is gone (#341, the
 * hub clears `question` and keeps the rest). Returns the changed ones; none when no answer points at it.
 */
export function questionDeleted(messages: readonly Message[], questionId: string): Message[] {
	return messages
		.filter((m) => m.answers?.questionMessageId === questionId && m.answers.question !== "")
		.map((m) => ({ ...m, answers: { ...(m.answers as MessageAnswers), question: "" } }));
}

/**
 * The message after a `message.edited` event: its body and cards as they are now (#87). An edit older than what is
 * known (a snapshot can be newer) or of a tombstone changes nothing.
 */
export function edited(message: Message, event: HubEventOf<typeof MESSAGE_EDITED>): Message {
	const { body, cards, version } = event.payload;
	if (message.deleted || version <= message.version) {
		return message;
	}
	const { cards: _cards, ...rest } = message;
	return {
		...rest,
		body,
		...(cards?.length ? { cards } : {}),
		version,
		editedAt: event.occurred_at,
	};
}

/**
 * The message after a `message.card_updated` event: the hub updated its own card in place (an ask's approval card,
 * #90). The body and the edited time stay: the author didn't edit it. An older update, or a tombstone, changes nothing.
 */
export function cardUpdated(
	message: Message,
	event: HubEventOf<typeof MESSAGE_CARD_UPDATED>,
): Message {
	const { cards, version } = event.payload;
	if (message.deleted || version <= message.version) {
		return message;
	}
	const { cards: _cards, ...rest } = message;
	return { ...rest, ...(cards?.length ? { cards } : {}), version };
}

/** The tombstone a `message.deleted` event leaves: what the message said is gone, who deleted it and when stay. */
export function tombstone(message: Message, event: HubEventOf<typeof MESSAGE_DELETED>): Message {
	const deleted: MessageDeletion = { at: event.occurred_at, by: event.actor };
	const { cards: _c, reactions: _r, answers: _a, anchor: _n, quote: _q, ...rest } = message;
	return { ...rest, body: "", deleted };
}

/**
 * A snapshot of a message never brings back an older version of it: an older snapshot can land after the event that
 * edited the message (a higher version) or deleted it (a tombstone).
 */
export function keepNewer(known: Message | undefined, snapshot: Message): Message {
	if (!known || snapshot.deleted) {
		return snapshot;
	}
	if (known.deleted || known.version > snapshot.version) {
		return known;
	}
	// Reactions don't change a message's version: what its events brought is at least as new as a snapshot's.
	const { reactions: _reactions, ...rest } = snapshot;
	return known.reactions ? { ...rest, reactions: known.reactions } : snapshot;
}

/**
 * The message after a `reaction.added` (`present`) or `reaction.removed` event: the event's actor now has, or no longer
 * has, that emoji on it. Both are idempotent (an actor counts once per emoji), an emoji keeps its place among the
 * others while anyone has it, and a tombstone has no reactions.
 */
export function reacted(
	message: Message,
	actor: Message["author"],
	emoji: string,
	present: boolean,
): Message {
	if (message.deleted) {
		return message;
	}
	const current = message.reactions ?? [];
	const known = current.find((reaction) => reaction.emoji === emoji);
	const has = known?.actors.some((a) => a.id === actor.id) ?? false;
	if (has === present) {
		return message;
	}
	let next: readonly Reaction[];
	if (present) {
		next = known
			? current.map((r) => (r === known ? { emoji, actors: [...r.actors, actor] } : r))
			: [...current, { emoji, actors: [actor] }];
	} else {
		next = current
			.map((r) => (r === known ? { emoji, actors: r.actors.filter((a) => a.id !== actor.id) } : r))
			.filter((r) => r.actors.length > 0);
	}
	const { reactions: _reactions, ...rest } = message;
	return next.length > 0 ? { ...rest, reactions: next } : rest;
}

/**
 * The message after someone was renamed (#402): its author, who reacted and who deleted it carry their names, so a
 * rename shows in messages already read. The same message comes back when nobody in it changes.
 */
export function renamedMessage(message: Message, change: NameChange): Message {
	const author = renamedActor(message.author, change);
	const reactions = message.reactions?.map((reaction) => {
		const actors = reaction.actors.map((actor) => renamedActor(actor, change));
		return actors.some((actor, i) => actor !== reaction.actors[i])
			? { ...reaction, actors }
			: reaction;
	});
	const by = message.deleted ? renamedActor(message.deleted.by, change) : null;
	const same =
		author === message.author &&
		(!reactions || reactions.every((reaction, i) => reaction === message.reactions?.[i])) &&
		(!message.deleted || by === message.deleted.by);
	if (same) {
		return message;
	}
	return {
		...message,
		author,
		...(reactions ? { reactions } : {}),
		...(message.deleted && by ? { deleted: { ...message.deleted, by } } : {}),
	};
}
