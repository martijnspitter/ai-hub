import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { usePlace } from "@/core/actions/use-place";
import { overviewPref } from "@/core/commands/ui-prefs.command";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { useSelectionRepository } from "@/core/repositories/use-selection.repository";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { SelectionServiceToken } from "@/core/services/selection.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { approvalAskIds, toEventRuns } from "@/features/cards";
import { toStateLabel, toThreadTitle } from "@/features/channels";
import { toSendContext } from "@/features/composer";
import { useUnreadThreadsRepository } from "@/features/inbox";
import {
	messageFocusScope,
	messageReactScope,
	toThreadMessageViewModels,
	useApprovalCards,
	usePendingSends,
} from "@/features/messages";
import { toNotifyViewModel } from "@/features/notifications";
import { type ChatSpace, SpacesServiceToken, spacePath, useSpace } from "@/features/spaces";
import { panelValue, parsePanel, withPanel } from "@/shared/lib/panel";
import { shortRepo } from "@/shared/lib/repos";
import { useThreadRepository } from "../repositories/use-thread.repository";
import { useThreadListHiddenRepository } from "../repositories/use-thread-list-hidden.repository";
import { toStateHint, toThreadListItemViewModels } from "../services/thread-list.mapper";
import { toThreadMoves } from "../services/thread-moves.mapper";
import type { OpenThreadViewModel } from "../types/thread.types";

/**
 * An open thread of a channel or direct conversation: a compact list of the space's threads (`[` hides it) and the thread
 * filling the rest (`Esc` closes it), with its messages oldest first and those on their way. Loaded on open, then live
 * from the event stream. `messageId` is the message a link to it asks to open at (a search result, #314).
 */
export function useOpenThread(space: ChatSpace, threadId: string, messageId = "", panel = "") {
	const service = useInjected(SpacesServiceToken);
	const actions = useInjected(ActionServiceToken);
	const { narrow, wide } = useLayoutRepository();
	const panelHidden = useUiPrefsRepository().folded.includes(overviewPref);
	const scopes = useInjected(ViewScopeServiceToken);
	const selection = useInjected(SelectionServiceToken);
	const scope = useId();
	const reacting = useSelectionRepository(messageReactScope(threadId));
	const { viewModel: page, handlers: spaceHandlers } = useSpace(space, scope);
	const { me, channel, threads, spaceId, target, link, title } = page;
	const thread = useThreadRepository(threadId);
	const cards = useApprovalCards(scope, [
		...threads.flatMap((t) => approvalAskIds(t.root.cards)),
		...thread.messages.flatMap((m) => approvalAskIds(m.cards)),
	]);
	const sends = usePendingSends(spaceId, threadId, target, cards.viewModel.meId);
	const unreadThreads = useUnreadThreadsRepository();
	const listHidden = useThreadListHiddenRepository(scope);
	const threadLoad = useLoadStatusRepository(scope, "thread");
	const loadThread = () => void scopes.track(scope, "thread", () => service.loadThread(threadId));

	useEffect(() => () => void scopes.end(scope), [scopes, scope]);
	useEffect(() => {
		void scopes.track(scope, "thread", () => service.loadThread(threadId));
	}, [scopes, scope, service, threadId]);

	// No rows: the thread actions move through the thread list. The list context is published all the same.
	useListSelection(scope, []);
	const threadList = toThreadListItemViewModels(
		threads,
		threadId,
		unreadThreads,
		me?.user.id ?? null,
	);
	const threadPath = spacePath(link, threadId);
	const threadMessages = toThreadMessageViewModels(thread.messages, cards.viewModel, threadPath);
	const panelOpen = parsePanel(panel)?.kind === "overview";
	const openThread: OpenThreadViewModel = {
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
		pending: sends.viewModel.pending,
	};

	// "Try again" under a failed turn (#279): asks the agent in the thread, like anyone would: a reply that mentions it.
	// The hub decides again whether it may wake up (its policy, a wake ask, the loop guard).
	const tryAgain = (agentHandle: string) => {
		if (me && spaceId) {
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

	// The hub decides who may close or reopen; the state changes when `thread.closed` / `thread.reopened` arrives.
	const threadState = thread.thread?.state ?? "open";
	const closeThread = () =>
		void actions.runById("thread.close", contextOf({ threadId, threadState }));
	const reopenThread = () =>
		void actions.runById("thread.reopen", contextOf({ threadId, threadState }));

	// Reactions (#359): the pointer or focus on a message makes it the one `r` reacts to; its picker is open or closed.
	const reactScope = messageReactScope(threadId);
	const onFocusMessage = (id: string) =>
		void selection.changeSelection(messageFocusScope(threadId), "set", [id], id);
	const closePicker = () =>
		reacting &&
		void actions.runById("reaction.close", contextOf({ reactScope, reactingMessageId: reacting }));
	// Mute and follow (#295) are toggles: the hub decides what a mode means, the setting arrives as `thread.notify_set`.
	const threadNotify = thread.thread?.notify ?? "normal";
	const toggleThreadMute = () =>
		void actions.runById("thread.toggleMute", contextOf({ threadId, threadNotify }));
	const toggleThreadFollow = () =>
		void actions.runById("thread.toggleFollow", contextOf({ threadId, threadNotify }));
	// The place for the command centre (#666): the thread, with its channel around it; the channel's own ids go along
	// so "mute the channel" works from the thread.
	usePlace(
		"thread",
		{
			threadId,
			...(channel
				? {
						channelId: channel.id,
						channelName: channel.name,
						channelNotify: channel.notify ?? "normal",
						channelRepo: channel.repo ?? "",
					}
				: {}),
		},
		space.kind === "channel" ? "channel" : null,
	);

	// From `xl` the remembered preference decides, but an explicit `?panel=overview` wins (#232, #546): hiding the panel
	// then also drops it from the URL, so both say the same.
	const toggleThreadPanel = () => {
		const path = openThread.panelPath;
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

	return {
		viewModel: {
			title,
			link,
			target,
			spaceId,
			older: page.older,
			thread: openThread,
		},
		handlers: {
			...cards.handlers,
			...sends.handlers,
			...spaceHandlers,
			onFocusMessage,
			onClosePicker: closePicker,
			onPick: (id: string) =>
				void actions.runById("reaction.pick", contextOf({ messageId: id, reactScope })),
			onReact: (id: string, emoji: string, mine: boolean) => {
				void actions.runById(
					mine ? "reaction.remove" : "reaction.add",
					contextOf({ messageId: id, emoji }),
				);
				closePicker();
			},
			onRetryThread: loadThread,
			onTryAgain: tryAgain,
			onToggleThreadList: () =>
				void actions.runById("thread.toggleList", contextOf({ listScope: scope })),
			onToggleThreadPanel: toggleThreadPanel,
			onOpenPath: (path: string) => void actions.runById("nav.open", contextOf({ path })),
			onCloseThread: closeThread,
			onReopenThread: reopenThread,
			onToggleThreadMute: toggleThreadMute,
			onToggleThreadFollow: toggleThreadFollow,
		},
	};
}
