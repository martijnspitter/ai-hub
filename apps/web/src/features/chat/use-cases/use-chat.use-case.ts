import { useCallback, useState } from "react";
import type { CommandResult } from "@/core/commands/command";
import { useInjected } from "@/core/di/use-injected";
import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { useLoad } from "@/core/use-cases/use-load";
import type { ThreadSummary } from "@/features/channels";
import { InboxServiceToken } from "@/features/inbox";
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
import type { Actor, ChatSpace, SpaceLink } from "../types/chat.types";
import type { CardContext } from "./card.view-model";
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
	const inbox = useInjected(InboxServiceToken);
	const me = useChatMeRepository();
	// An approval card's answer that can't be undone waits here for its confirmation (#90).
	const [confirming, setConfirming] = useState<CardContext["confirming"]>(null);
	const cardContext: CardContext = { meId: me?.user.id ?? null, confirming };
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

	// The agents you talk to here, whose presence the header shows: yours with yourself, the others' agents in a
	// direct conversation (#16).
	const agents =
		space.kind === "self"
			? me
				? [{ id: me.agent.id, name: me.agent.display_name }]
				: []
			: space.kind === "direct" && conversation
				? conversation.participantIds
						.map((id) => actors[id])
						.filter((actor): actor is Actor => actor?.type === "agent" && actor.id !== me?.agent.id)
						.map((actor) => ({ id: actor.id, name: actor.display_name }))
				: [];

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
		.map((summary) => toTimelineItem(summary, threadId, cardContext));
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
				messages: thread.messages.map((message) => toMessageViewModel(message, cardContext)),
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

	// The hub decides who may answer; the card changes when message.card_updated arrives.
	const answerAsk = (askId: string, answer: string, confirm: boolean) => {
		if (confirm) {
			setConfirming({ askId, answer });
			return;
		}
		setConfirming(null);
		void inbox.answer(null, askId, answer);
	};
	const confirmAnswer = () => {
		if (confirming) {
			setConfirming(null);
			void inbox.answer(null, confirming.askId, confirming.answer);
		}
	};

	return {
		viewModel: {
			title,
			subtitle,
			agents,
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
			onAnswer: answerAsk,
			onConfirmAnswer: confirmAnswer,
			onCancelAnswer: () => setConfirming(null),
		},
	};
}

function toTimelineItem(
	summary: ThreadSummary,
	openId: string | null,
	context: CardContext,
): TimelineItemViewModel {
	return {
		id: summary.id,
		message: toMessageViewModel(summary.root, context),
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
