// API → feature types for channels, threads and messages. Other features' adapters reuse them via the index.
import type { components } from "@/shared/api/schema.gen";
import {
	type Channel,
	type Message,
	type MessageAnswers,
	type ThreadSummary,
	toNotifyMode,
} from "../types/channel.types";

type ApiChannel = components["schemas"]["Channel"];
type ApiThread = components["schemas"]["Thread"];
type ApiMessage = components["schemas"]["Message"];
type ApiAnswers = components["schemas"]["MessageAnswers"];

/** Clients tolerate kinds they don't know (wake asks post no answer): treated as text. */
function toAnswers(answers: ApiAnswers): MessageAnswers {
	return {
		askId: answers.ask_id,
		questionMessageId: answers.question_message_id,
		question: answers.question,
		kind: answers.kind === "choice" || answers.kind === "approve" ? answers.kind : "text",
		answer: answers.answer,
		answerLabel: answers.answer_label,
		...(answers.note ? { note: answers.note } : {}),
	};
}

export function toChannel(channel: ApiChannel): Channel {
	return {
		id: channel.id,
		name: channel.name,
		topic: channel.topic,
		isMember: channel.is_member,
		memberCount: channel.member_count,
		...(channel.repo ? { repo: channel.repo } : {}),
		...(channel.repo && channel.repo_removed ? { repoRemoved: true } : {}),
		...(channel.notify ? { notify: toNotifyMode(channel.notify) } : {}),
		...(channel.starred ? { starred: true } : {}),
	};
}

export function toThread(thread: ApiThread): ThreadSummary {
	return {
		id: thread.id,
		channelId: thread.channel_id,
		root: toMessage(thread.root),
		replyCount: thread.reply_count,
		lastActivityAt: thread.last_activity_at,
		...(thread.repo ? { repo: thread.repo } : {}),
		...(thread.repo && thread.repo_removed ? { repoRemoved: true } : {}),
		// Clients tolerate states they don't know (the API says so): treated as open.
		state: thread.state === "closed" || thread.state === "archived" ? thread.state : "open",
		...(thread.close_reason ? { closeReason: thread.close_reason } : {}),
		...(thread.closed_at ? { closedAt: thread.closed_at } : {}),
		...(thread.archived_at ? { archivedAt: thread.archived_at } : {}),
		nothingOpen: thread.nothing_open,
		...(thread.notify ? { notify: toNotifyMode(thread.notify) } : {}),
	};
}

export function toMessage(message: ApiMessage): Message {
	return {
		id: message.id,
		threadId: message.thread_id,
		channelId: message.channel_id,
		author: message.author,
		body: message.body,
		...(message.mentions?.length ? { mentions: message.mentions.map(({ id }) => id) } : {}),
		...(message.cards?.length
			? { cards: message.cards.map(({ type, version, data }) => ({ type, version, data })) }
			: {}),
		...(message.anchor ? { anchor: message.anchor } : {}),
		...(message.anchor && message.quote ? { quote: message.quote } : {}),
		via:
			message.via &&
			(message.via.harness ||
				message.via.label ||
				message.via.repo ||
				message.via.mode ||
				message.via.session_id)
				? message.via
				: null,
		createdAt: message.created_at,
		version: message.version,
		...(message.edited_at ? { editedAt: message.edited_at } : {}),
		...(message.reactions?.length
			? { reactions: message.reactions.map(({ emoji, actors }) => ({ emoji, actors })) }
			: {}),
		...(message.answers && !message.deleted_at ? { answers: toAnswers(message.answers) } : {}),
		...(message.deleted_at && message.deleted_by
			? { deleted: { at: message.deleted_at, by: message.deleted_by } }
			: {}),
		...(message.scheduled_for ? { scheduledFor: message.scheduled_for } : {}),
	};
}
