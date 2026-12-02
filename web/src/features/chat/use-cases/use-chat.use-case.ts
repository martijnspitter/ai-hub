import { useCallback, useState } from "react";
import type { CommandResult } from "@/core/commands/command";
import { useInjected } from "@/core/di/use-injected";
import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { useLoad } from "@/core/use-cases/use-load";
import type { ThreadSummary } from "@/features/channels";
import { compareTimestamps } from "@/shared/lib/timestamps";
import { useChatChannelRepository } from "../repositories/use-chat-channels.repository";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import {
	useConversationRepository,
	useConversationsRepository,
} from "../repositories/use-conversations.repository";
import { usePendingMessagesRepository } from "../repositories/use-pending-messages.repository";
import {
	useOlderThreadsCursorRepository,
	useSpaceThreadsRepository,
} from "../repositories/use-space-threads.repository";
import { useThreadRepository } from "../repositories/use-thread.repository";
import {
	ChatServiceToken,
	type OlderThreadsSpace,
	type SendTarget,
} from "../services/chat.service";
import type { ChatSpace, SpaceLink } from "../types/chat.types";
import { conversationLabel, participantHandles } from "./conversation-label";
import {
	type MessageViewModel,
	type PendingMessageViewModel,
	toMessageViewModel,
	toPendingMessageViewModel,
} from "./message.view-model";

export interface TimelineItemViewModel {
	readonly id: string;
	readonly message: MessageViewModel;
	readonly replies: string;
	readonly lastReply: string;
	readonly isOpen: boolean;
}

const done: Promise<CommandResult<void>> = Promise.resolve({ ok: true, value: undefined });

/**
 * A channel or direct conversation as a chat: top-level messages oldest first (each starts a thread), the open thread
 * beside it, and messages on their way. Loaded on open, then live from the event stream.
 */
export function useChat(space: ChatSpace, threadId: string | null) {
	const service = useInjected(ChatServiceToken);
	const me = useChatMeRepository();
	const { self, actors, loaded: conversationsLoaded } = useConversationsRepository();
	const channelName = space.kind === "channel" ? space.channel : null;
	const conversationId = space.kind === "direct" ? space.conversationId : null;
	const channel = useChatChannelRepository(channelName);
	const conversation = useConversationRepository(conversationId);
	const selfId = self?.id ?? null;
	const spaceId = channelName !== null ? (channel?.id ?? null) : (conversationId ?? selfId);

	const threads = useSpaceThreadsRepository(spaceId);
	const olderCursor = useOlderThreadsCursorRepository(spaceId);
	const [loadingOlderOf, setLoadingOlderOf] = useState<string | null>(null);
	const pending = usePendingMessagesRepository(spaceId);
	const thread = useThreadRepository(threadId);

	const space$ = useLoad(
		useCallback(() => {
			if (channelName !== null) {
				return service.loadChannel(channelName);
			}
			const id = conversationId ?? selfId;
			return id ? service.loadConversation(id) : done;
		}, [service, channelName, conversationId, selfId]),
	);
	const thread$ = useLoad(
		useCallback(() => (threadId ? service.loadThread(threadId) : done), [service, threadId]),
	);

	const target: SendTarget | null =
		space.kind === "channel"
			? channel
				? { kind: "channel", channelId: channel.id }
				: null
			: space.kind === "direct"
				? { kind: "direct", conversationId: space.conversationId }
				: me
					? { kind: "self", conversationId: selfId, partnerHandle: me.agent.handle }
					: null;
	const link: SpaceLink =
		space.kind === "channel"
			? { kind: "channel", channel: space.channel }
			: space.kind === "direct"
				? { kind: "direct", conversationId: space.conversationId }
				: { kind: "self" };

	let title = "";
	let subtitle = "";
	switch (space.kind) {
		case "channel":
			title = translate("channels.name", { name: space.channel });
			subtitle = channel?.topic ?? "";
			break;
		case "direct":
			title = conversation
				? conversationLabel(conversation, actors, me)
				: translate("chat.loading");
			subtitle = conversation ? participantHandles(conversation, actors) : "";
			break;
		case "self":
			title = me?.agent.display_name ?? "";
			subtitle = translate("chat.self.description");
	}

	const timeline = [...threads]
		.sort(
			(a, b) => compareTimestamps(a.root.createdAt, b.root.createdAt) || a.id.localeCompare(b.id),
		)
		.map((summary) => toTimelineItem(summary, threadId));
	const waiting =
		space.kind === "self" && !conversationsLoaded
			? "loading"
			: space.kind === "self" && selfId === null
				? "ready"
				: space$.status;
	const openThread = threadId
		? {
				id: threadId,
				status: thread$.status,
				messages: thread.messages.map(toMessageViewModel),
				pending: pending
					.filter((message) => message.threadId === threadId)
					.map(toPendingMessageViewModel),
			}
		: null;

	const olderSpace: OlderThreadsSpace | null =
		spaceId === null
			? null
			: space.kind === "channel"
				? { kind: "channel", channelId: spaceId }
				: { kind: "direct", conversationId: spaceId };
	const loadOlder = async () => {
		if (!olderSpace || typeof olderCursor !== "string" || loadingOlderOf === olderCursor) {
			return;
		}
		setLoadingOlderOf(olderCursor);
		await service.loadOlderThreads(olderSpace, olderCursor);
		// On success the cursor moves on; on failure a notice says why and the button offers it again.
		setLoadingOlderOf(null);
	};

	const retrySend = (clientId: string) => {
		const message = pending.find((candidate) => candidate.clientId === clientId);
		if (message && target) {
			void service.send({
				target,
				threadId: message.threadId,
				body: message.body,
				author: message.author,
				clientId,
			});
		}
	};

	return {
		viewModel: {
			title,
			subtitle,
			link,
			target,
			spaceId,
			status: waiting,
			timeline,
			isEmpty: timeline.length === 0,
			older:
				typeof olderCursor !== "string"
					? ("none" as const)
					: loadingOlderOf === olderCursor
						? ("loading" as const)
						: ("more" as const),
			pending: pending
				.filter((message) => message.threadId === null)
				.map(toPendingMessageViewModel) as readonly PendingMessageViewModel[],
			composerLabel: translate("chat.composer.label", { name: title }),
			thread: openThread,
		},
		handlers: {
			onRetryLoad: space$.retry,
			onLoadOlder: () => void loadOlder(),
			onRetryThread: thread$.retry,
			onRetrySend: retrySend,
			onDiscard: (clientId: string) => void service.discard(clientId),
		},
	};
}

function toTimelineItem(summary: ThreadSummary, openId: string | null): TimelineItemViewModel {
	return {
		id: summary.id,
		message: toMessageViewModel(summary.root),
		replies:
			summary.replyCount === 0
				? translate("chat.reply")
				: summary.replyCount === 1
					? translate("threads.replies.one")
					: translate("threads.replies.other", { count: summary.replyCount }),
		lastReply:
			summary.replyCount === 0
				? ""
				: translate("threads.lastActivity", { time: formatDateTime(summary.lastActivityAt) }),
		isOpen: summary.id === openId,
	};
}
