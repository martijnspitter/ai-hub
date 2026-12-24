import { translate } from "@/core/i18n/translate";
import { type Channel, type ThreadSummary, toThreadTitle } from "@/features/channels";
import type { ChatMe, DirectConversation } from "@/features/direct-conversations";
import { conversationLabel } from "@/features/direct-conversations";
import type { ScheduledMessage } from "@/features/scheduled-messages";

/** Where a scheduled message goes, as the list says it. */
export interface ScheduledPlace {
	/** `#dev`, `Anna`; empty while it is not known yet. */
	readonly where: string;
	/** The title of the thread it replies in; empty for a new thread, or while the thread is not known yet. */
	readonly threadTitle: string;
}

/** What names a place: the channels, the direct conversations (by id, see `directLabelsOf`) and the threads that are known. */
export interface PlaceSources {
	readonly channels: readonly Channel[];
	/** The direct conversation's label by its id. */
	readonly directLabels: Readonly<Record<string, string>>;
	readonly threads: readonly ThreadSummary[];
}

/** Each direct conversation's label by its id: who else is in it. */
export function directLabelsOf(
	conversations: readonly DirectConversation[],
	actors: Parameters<typeof conversationLabel>[1],
	me: ChatMe | null,
): Readonly<Record<string, string>> {
	return Object.fromEntries(
		conversations.map((conversation) => [
			conversation.id,
			conversationLabel(conversation, actors, me),
		]),
	);
}

/** The place of one scheduled message, from what the store knows of the space and the thread it goes to. */
export function placeOf(message: ScheduledMessage, sources: PlaceSources): ScheduledPlace {
	const channel = sources.channels.find((candidate) => candidate.id === message.spaceId);
	const thread =
		message.threadId === null
			? undefined
			: sources.threads.find((candidate) => candidate.id === message.threadId);
	return {
		where: channel
			? translate("channels.name", { name: channel.name })
			: (sources.directLabels[message.spaceId] ?? ""),
		threadTitle: thread ? toThreadTitle(thread.root) : "",
	};
}

/** The ids of the threads scheduled replies go to that the store does not have yet: they are read, to name them. */
export function unknownThreadIds(
	messages: readonly ScheduledMessage[],
	threads: readonly ThreadSummary[],
): readonly string[] {
	const known = new Set(threads.map((thread) => thread.id));
	return [
		...new Set(
			messages.flatMap((message) =>
				message.threadId !== null && !known.has(message.threadId) ? [message.threadId] : [],
			),
		),
	].sort();
}
