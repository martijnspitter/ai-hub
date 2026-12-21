import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { usePlace } from "@/core/actions/use-place";
import type { CommandResult } from "@/core/commands/command";
import { overviewPref } from "@/core/commands/ui-prefs.command";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { useSelectionRepository } from "@/core/repositories/use-selection.repository";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { SelectionServiceToken } from "@/core/services/selection.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import {
	AsksServiceToken,
	useAskAnswerNotesRepository,
	useAskConfirmationRepository,
	useAskContextsRepository,
	useAskNotesRepository,
	useAskReads,
	usePendingAnswersByAskRepository,
} from "@/features/asks";
import { approvalAskIds, type CardContext, toEventRuns } from "@/features/cards";
import { toStateLabel, toThreadTitle } from "@/features/channels";
import { type SendTarget, toSendContext } from "@/features/composer";
import { useAskDetailsRepository, useUnreadThreadsRepository } from "@/features/inbox";
import { toNotifyViewModel } from "@/features/notifications";
import { panelValue, parsePanel, withPanel } from "@/shared/lib/panel";
import { shortRepo } from "@/shared/lib/repos";
import { compareTimestamps } from "@/shared/lib/timestamps";
import { useChatChannelRepository } from "../repositories/use-chat-channels.repository";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import {
	useConversationRepository,
	useConversationsRepository,
} from "../repositories/use-conversations.repository";
import { usePendingMessagesRepository } from "../repositories/use-pending-messages.repository";
import {
	useArchivedThreadsRepository,
	useOlderThreadsCursorRepository,
	useSpaceThreadsRepository,
} from "../repositories/use-space-threads.repository";
import { useThreadRepository } from "../repositories/use-thread.repository";
import { useThreadListHiddenRepository } from "../repositories/use-thread-list-hidden.repository";
import { ChatServiceToken, type OlderThreadsSpace } from "../services/chat.service";
import { conversationLabel, participantHandles } from "../services/conversation-label.mapper";
import { toPendingMessageViewModel, toThreadMessageViewModels } from "../services/message.mapper";
import { messageFocusScope, messageReactScope } from "../services/message-scope.mapper";
import { spacePath } from "../services/space-link.mapper";
import { toStateHint, toThreadListItemViewModels } from "../services/thread-list.mapper";
import { toThreadMoves } from "../services/thread-moves.mapper";
import { toTimelineItemViewModel } from "../services/timeline.mapper";
import type { Actor, ChatSpace, SpaceLink } from "../types/chat.types";
import type { PendingMessageViewModel } from "../types/message.types";
import type { OpenThreadViewModel } from "../types/thread.types";

const done: Promise<CommandResult<void>> = Promise.resolve({ ok: true, value: undefined });

/**
 * A channel or direct conversation as a chat: top-level messages oldest first (each starts a thread) and messages on
 * their way; with a thread open, a compact list of the threads (`[` hides it) and the thread filling the rest (`Esc`
 * closes it). Loaded on open, then live from the event stream. `messageId` is the message a link to it asks to open at
 * (a search result, #314). `archived` is the channel's "Archived" filter (#287): its archived threads instead of the live ones.
 */
export function useChat(
	space: ChatSpace,
	threadId: string | null,
	messageId = "",
	panel = "",
	archived = false,
) {
	const service = useInjected(ChatServiceToken);
	const askService = useInjected(AsksServiceToken);
	const actions = useInjected(ActionServiceToken);
	const { narrow, wide } = useLayoutRepository();
	const panelHidden = useUiPrefsRepository().folded.includes(overviewPref);
	const scopes = useInjected(ViewScopeServiceToken);
	const selection = useInjected(SelectionServiceToken);
	const scope = useId();
	const reacting = useSelectionRepository(messageReactScope(threadId ?? ""));
	const me = useChatMeRepository();
	// An approval card's answer that can't be undone waits here for its confirmation (#90).
	const confirming = useAskConfirmationRepository(scope);
	const pendingAnswers = usePendingAnswersByAskRepository();
	const { self, actors, loaded: conversationsLoaded } = useConversationsRepository();
	const channelName = space.kind === "channel" ? space.channel : null;
	const conversationId = space.kind === "direct" ? space.conversationId : null;
	const channel = useChatChannelRepository(channelName);
	const conversation = useConversationRepository(conversationId);
	const selfId = self?.id ?? null;
	const spaceId = channelName !== null ? (channel?.id ?? null) : (conversationId ?? selfId);

	const showArchived = archived && channelName !== null && threadId === null;
	const liveThreads = useSpaceThreadsRepository(spaceId);
	const archivedThreads = useArchivedThreadsRepository(spaceId);
	const threads = showArchived ? archivedThreads : liveThreads;
	const olderCursor = useOlderThreadsCursorRepository(spaceId);
	// Each page of older threads is its own request, by the cursor it starts after.
	const loadingOlder =
		useRequestStatusRepository(scope, `older:${String(olderCursor)}`) === "pending";
	const pending = usePendingMessagesRepository(spaceId);
	const thread = useThreadRepository(threadId);
	const inboxDetails = useAskDetailsRepository();
	// The asks the inbox doesn't have (a deep link before it loaded, an answered ask) are read by id, once (#621).
	const readDetails = useAskReads(
		[
			...new Set([
				...threads.flatMap((t) => approvalAskIds(t.root.cards)),
				...thread.messages.flatMap((m) => approvalAskIds(m.cards)),
			]),
		].filter((id) => !(id in inboxDetails)),
	);
	const cardContext: CardContext = {
		meId: me?.user.id ?? null,
		confirming: confirming && { askId: confirming.askId, answer: confirming.answer },
		pending: pendingAnswers,
		notes: useAskNotesRepository(),
		details: { ...readDetails, ...inboxDetails },
		expanded: useAskContextsRepository(),
		answerNotes: useAskAnswerNotesRepository(),
		narrow,
	};
	const unreadThreads = useUnreadThreadsRepository();
	const listHidden = useThreadListHiddenRepository(scope);
	const spaceLoad = useLoadStatusRepository(scope, "space");
	const threadLoad = useLoadStatusRepository(scope, "thread");
	const loadSpace = () =>
		void scopes.track(scope, "space", () =>
			service.loadSpace(channelName, conversationId ?? selfId),
		);
	const loadThread = () =>
		void scopes.track(scope, "thread", () => (threadId ? service.loadThread(threadId) : done));

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
	useEffect(() => {
		void scopes.track(scope, "space", () =>
			service.loadSpace(channelName, conversationId ?? selfId, showArchived),
		);
	}, [scopes, scope, service, channelName, conversationId, selfId, showArchived]);
	useEffect(() => {
		void scopes.track(scope, "thread", () => (threadId ? service.loadThread(threadId) : done));
	}, [scopes, scope, service, threadId]);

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
			title = translate("nav.me");
			subtitle = translate("chat.self.description");
	}

	const timeline = [...threads]
		.sort(
			(a, b) => compareTimestamps(a.root.createdAt, b.root.createdAt) || a.id.localeCompare(b.id),
		)
		.map((summary) => toTimelineItemViewModel(summary, cardContext, spacePath(link, summary.id)));
	// Without a thread open, the timeline is the list of threads: `j`/`k`/`enter` select and open one. (With a thread
	// open the thread actions move through the thread list.)
	const list = useListSelection(
		scope,
		threadId
			? []
			: timeline.map((item) => ({
					id: item.id,
					openPath: item.path,
					// The selected thread closes or archives with `x` and `shift+E` (#584).
					itemContexts: ["thread-row"],
					itemData: {
						threadId: item.id,
						threadState: threads.find((t) => t.id === item.id)?.state ?? "open",
					},
				})),
	);
	const waiting =
		space.kind === "self" && !conversationsLoaded
			? "loading"
			: space.kind === "self" && selfId === null
				? "ready"
				: spaceLoad;
	const threadList = threadId
		? toThreadListItemViewModels(threads, threadId, unreadThreads, me?.user.id ?? null)
		: [];
	const threadPath = threadId ? spacePath(link, threadId) : "";
	const threadMessages = threadId
		? toThreadMessageViewModels(thread.messages, cardContext, threadPath)
		: [];
	const panelOpen = parsePanel(panel)?.kind === "overview";
	const openThread: OpenThreadViewModel | null = threadId
		? {
				id: threadId,
				title: toThreadTitle(thread.thread?.root ?? thread.messages[0]),
				repo: thread.thread?.repo ?? "",
				repoLabel: thread.thread?.repo ? shortRepo(thread.thread.repo) : "",
				repoRemoved: thread.thread?.repoRemoved ?? false,
				repoHint: thread.thread?.repo
					? translate(thread.thread.repoRemoved ? "repos.thread.removedHint" : "thread.repo.hint", {
							repo: thread.thread.repo,
						})
					: "",
				state: thread.thread?.state ?? "open",
				stateLabel: (thread.thread && toStateLabel(thread.thread)) ?? "",
				stateHint: thread.thread ? toStateHint(thread.thread) : "",
				suggestClose: thread.thread?.state === "open" && thread.thread.nothingOpen,
				backLabel: translate("thread.back", { space: title }),
				spaceTitle: title,
				status: threadLoad,
				notify: toNotifyViewModel(thread.thread?.notify, translate("notify.thread"), {
					mute: "m",
					follow: "f",
				}),
				listHidden,
				focusedMessageId: messageId,
				// What the thread's actions need: where closing it goes, and the scope its list is hidden by.
				closePath: panelOpen ? threadPath : spacePath(link),
				panelOpen,
				threadPath,
				narrow,
				panelPath: withPanel(threadPath, panelOpen ? null : panelValue.overview),
				panelWide: wide,
				panelHidden,
				// `?panel=overview` always shows it; from `xl` it is also beside the thread unless the person hid it.
				panelShown: panelOpen || (wide && !panelHidden),
				reactingMessageId: reacting ?? "",
				listScope: scope,
				moves: toThreadMoves(
					link,
					threadList.map((item) => item.id),
					threadId,
				),
				list: threadList,
				messages: threadMessages,
				rows: toEventRuns(threadMessages),
				myUserId: me?.user.id ?? null,
				myMessageIds: new Set(
					thread.messages
						.filter((m) => m.author.id === me?.actor.id || m.author.id === me?.user.id)
						.map((m) => m.id),
				),
				pending: pending
					.filter((message) => message.threadId === threadId)
					.map((message) => toPendingMessageViewModel(message, cardContext.meId)),
			}
		: null;

	const olderSpace: OlderThreadsSpace | null =
		spaceId === null
			? null
			: space.kind === "channel"
				? { kind: "channel", channelId: spaceId }
				: { kind: "direct", conversationId: spaceId };
	const loadOlder = () => {
		if (!olderSpace || typeof olderCursor !== "string" || loadingOlder) {
			return;
		}
		// On success the cursor moves on; on failure a notice says why and the button offers it again.
		void scopes.track(scope, `older:${olderCursor}`, () =>
			olderSpace.kind === "channel"
				? actions.request(
						"channel.loadOlderThreads",
						contextOf({ channelId: olderSpace.channelId, after: olderCursor }),
					)
				: actions.request(
						"conversation.loadOlderThreads",
						contextOf({ conversationId: olderSpace.conversationId, after: olderCursor }),
					),
		);
	};

	// The first message to your own agent starts that conversation, and the chat then has it in its list before the
	// composer posts into it (the composer asks, through `startConversation`).
	const startConversation = async (partnerHandle: string): Promise<string | null> => {
		const started = await actions.runById(
			"conversation.start",
			contextOf({ handles: partnerHandle }),
		);
		if (!started?.ok) {
			return null;
		}
		await service.loadConversations();
		return started.value as string;
	};

	const retrySend = (clientId: string) => {
		const message = pending.find((candidate) => candidate.clientId === clientId);
		if (message) {
			void actions.runById(
				"message.send",
				contextOf(
					toSendContext({
						kind: target?.kind === "channel" ? "channel" : "direct",
						spaceId: message.spaceId,
						threadId: message.threadId,
						body: message.body,
						author: message.author,
						...(message.repo ? { repo: message.repo } : {}),
						...(message.addressed ? { addressed: message.addressed } : {}),
						clientId,
					}),
				),
			);
		}
	};

	// "Try again" under a failed turn (#279): asks the agent in the thread, like anyone would: a reply that mentions it.
	// The hub decides again whether it may wake up (its policy, a wake ask, the loop guard).
	const tryAgain = (agentHandle: string) => {
		if (threadId && me && spaceId) {
			void actions.runById(
				"message.send",
				contextOf(
					toSendContext({
						kind: target?.kind === "channel" ? "channel" : "direct",
						spaceId,
						threadId,
						body: translate("activity.tryAgain.message", { handle: agentHandle }),
						author: me.actor,
					}),
				),
			);
		}
	};

	// The hub decides who may answer; the card changes when message.card_updated arrives.
	const answerAsk = (askId: string, answer: string, confirm: boolean, note = "") => {
		if (!confirm) {
			void askService.changeConfirmation(scope, null);
		}
		void actions.runById(
			"ask.answer",
			contextOf({ askId, answer, confirm: String(confirm), scope, note }),
		);
	};
	const confirmAnswer = () => {
		if (confirming) {
			void askService.changeConfirmation(scope, null);
			void actions.runById(
				"ask.answer",
				contextOf({
					askId: confirming.askId,
					answer: confirming.answer,
					confirm: "false",
					now: "true",
					note: confirming.note ?? "",
				}),
			);
		}
	};

	// The hub decides who may close or reopen; the state changes when `thread.closed` / `thread.reopened` arrives.
	const threadState = thread.thread?.state ?? "open";
	const closeThread = () =>
		threadId && void actions.runById("thread.close", contextOf({ threadId, threadState }));
	const reopenThread = () =>
		threadId && void actions.runById("thread.reopen", contextOf({ threadId, threadState }));

	// Reactions (#359): the pointer or focus on a message makes it the one `r` reacts to; its picker is open or closed.
	const reactScope = threadId ? messageReactScope(threadId) : "";
	const onFocusMessage = (id: string) =>
		threadId && void selection.changeSelection(messageFocusScope(threadId), "set", [id], id);
	const closePicker = () =>
		reactScope &&
		reacting &&
		void actions.runById("reaction.close", contextOf({ reactScope, reactingMessageId: reacting }));
	const reactions = {
		onFocusMessage,
		onClosePicker: closePicker,
		onPick: (id: string) =>
			reactScope && void actions.runById("reaction.pick", contextOf({ messageId: id, reactScope })),
		onReact: (id: string, emoji: string, mine: boolean) => {
			void actions.runById(
				mine ? "reaction.remove" : "reaction.add",
				contextOf({ messageId: id, emoji }),
			);
			closePicker();
		},
	};
	// Mute and follow (#295) are toggles: the hub decides what a mode means, the setting arrives as `thread.notify_set`.
	const threadNotify = thread.thread?.notify ?? "normal";
	const toggleThreadMute = () =>
		threadId && void actions.runById("thread.toggleMute", contextOf({ threadId, threadNotify }));
	const toggleThreadFollow = () =>
		threadId && void actions.runById("thread.toggleFollow", contextOf({ threadId, threadNotify }));
	const channelNotify = channel?.notify ?? "normal";
	// The place for the command centre (#666): a thread comes first, with its channel around it; the channel's own
	// ids go along so "mute the channel" works from the thread.
	const channelIds = channel
		? {
				channelId: channel.id,
				channelName: channel.name,
				channelNotify,
				channelRepo: channel.repo ?? "",
			}
		: {};
	usePlace(
		threadId !== null
			? "thread"
			: space.kind === "channel"
				? "channel"
				: space.kind === "direct"
					? "direct"
					: null,
		threadId !== null ? { threadId, ...channelIds } : channelIds,
		threadId !== null && space.kind === "channel" ? "channel" : null,
	);
	const toggleChannelMute = () =>
		channel &&
		void actions.runById("channel.toggleMute", contextOf({ channelId: channel.id, channelNotify }));
	const chooseChannelRepo = () =>
		channel &&
		void actions.runById(
			"channel.chooseRepo",
			contextOf({ channelId: channel.id, channelRepo: channel.repo ?? "" }),
		);
	const toggleChannelFollow = () =>
		channel &&
		void actions.runById(
			"channel.toggleFollow",
			contextOf({ channelId: channel.id, channelNotify }),
		);

	// From `xl` the remembered preference decides, but an explicit `?panel=overview` wins (#232, #546): hiding the panel
	// then also drops it from the URL, so both say the same.
	const toggleThreadPanel = () => {
		const path = openThread?.panelPath ?? "";
		if (!wide || !panelOpen) {
			void actions.runById(
				"thread.overview",
				contextOf({ panelPath: path, ...(wide ? { panelWide: "true" } : {}) }),
			);
			return;
		}
		if (!panelHidden) {
			void actions.runById("thread.overview", contextOf({ panelPath: path, panelWide: "true" }));
		}
		void actions.runById("nav.open", contextOf({ path }));
	};

	const toggleThreadList = () =>
		void actions.runById("thread.toggleList", contextOf({ listScope: scope }));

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
			selectedId: list.selectedId,
			isEmpty: timeline.length === 0,
			archived: showArchived,
			channelId: channel?.id ?? "",
			channelNotifyMode: channelNotify,
			channelRepo: channel?.repo ?? "",
			channelRepoRemoved: channel?.repoRemoved ?? false,
			// Any member may set it (`set_channel_repo`); the hub says who is one.
			canSetChannelRepo: channel?.isMember ?? false,
			agentsCount: translate("chat.agents.count", { count: String(agents.length) }),
			channelMenuLabel: channel
				? translate("channel.menu.label", {
						name: translate("channels.name", { name: channel.name }),
					})
				: "",
			channelNotify: channel
				? toNotifyViewModel(
						channel.notify,
						translate("channels.name", { name: channel.name }),
						null,
					)
				: null,
			older:
				showArchived || typeof olderCursor !== "string"
					? ("none" as const)
					: loadingOlder
						? ("loading" as const)
						: ("more" as const),
			pending: pending
				.filter((message) => message.threadId === null)
				.map((message) =>
					toPendingMessageViewModel(message, cardContext.meId),
				) as readonly PendingMessageViewModel[],
			composerLabel: translate("chat.composer.label", {
				name: space.kind === "self" ? (me?.agent.display_name ?? title) : title,
			}),
			thread: openThread,
		},
		handlers: {
			...list.handlers,
			...reactions,
			onRetryLoad: loadSpace,
			onLoadOlder: loadOlder,
			onRetryThread: loadThread,
			onRetrySend: retrySend,
			onStartConversation: startConversation,
			onTryAgain: tryAgain,
			onDiscard: (clientId: string) =>
				void actions.runById("message.discard", contextOf({ clientId })),
			onAnswer: answerAsk,
			onConfirmAnswer: confirmAnswer,
			onCancelAnswer: () => void askService.changeConfirmation(scope, null),
			onToggleContext: (askId: string, expanded: boolean) =>
				void actions.runById(
					"ask.context",
					contextOf({ askId, hasContext: "true", expanded: String(expanded) }),
				),
			onOpenNote: (askId: string) =>
				void actions.runById("ask.note", contextOf({ askId, canNote: "true" })),
			onChangeNote: (askId: string, text: string) => void askService.changeNote(askId, { text }),
			onToggleThreadList: toggleThreadList,
			onToggleThreadPanel: toggleThreadPanel,
			onOpenPath: (path: string) => void actions.runById("nav.open", contextOf({ path })),
			onCloseThread: closeThread,
			onReopenThread: reopenThread,
			onToggleThreadMute: toggleThreadMute,
			onToggleThreadFollow: toggleThreadFollow,
			onToggleChannelMute: toggleChannelMute,
			onToggleChannelFollow: toggleChannelFollow,
			onChooseChannelRepo: chooseChannelRepo,
		},
	};
}
