import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useAppInViewRepository } from "@/core/repositories/use-app-in-view.repository";
import { useSelectionRepository } from "@/core/repositories/use-selection.repository";
import { useServiceConnectedRepository } from "@/core/repositories/use-service-connected.repository";
import { useSyncCursorRepository } from "@/core/repositories/use-sync-cursor.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useUnreadThreadsRepository } from "@/features/inbox";
import { messageFocusScope, messageReactScope } from "../services/message-scope.mapper";
import type { ThreadMoves } from "../types/thread.types";

/**
 * An open thread tells the action system it is on screen (`Esc` leaves it, `[` hides the list, `]` shows (below `xl`) or hides and shows (from `xl`) the details panel,
 * `j`/`k`/`g g`/`G` move through it), with the thread and its state (so `x` closes it and `shift+R` reopens it, #287) and your mute and follow setting
 * (`m` and `f`, #295), the message the pointer or focus is on (`messageId`, so `r` reacts to it, #359) and where the
 * picker is kept (`reactScope`) with the message whose picker is open (`reactingMessageId`, so closing it is offered only
 * then, #681), where leaving it goes, the scope the list is hidden by and where the moves go. It ends with the
 * thread.
 *
 * An open thread also counts as read (#238) while you are looking at the app: your open mention, dm and reply items
 * in it become done (`thread.markRead`, up to the newest event you have seen, so a message that arrives just after
 * isn't swallowed) and its browser notifications close. That covers opening it, messages that arrive while it is open
 * and coming back to the app; nothing is marked while the tab is hidden or unfocused. Asks stay open.
 */
export function useThreadActions(
	threadId: string,
	closePath: string,
	panelPath: string,
	panelWide: boolean,
	listScope: string,
	moves: ThreadMoves,
	state: string,
	notify: string,
	inChannel: boolean,
) {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const inView = useAppInViewRepository();
	const cursor = useSyncCursorRepository();
	const linear = useServiceConnectedRepository("linear");
	const unread = useUnreadThreadsRepository()[threadId] ?? 0;
	const reactScope = messageReactScope(threadId);
	const messageId = useSelectionRepository(messageFocusScope(threadId)) ?? "";
	const reactingMessageId = useSelectionRepository(reactScope) ?? "";
	const { previousPath, nextPath, firstPath, lastPath } = moves;

	useEffect(() => {
		void actions.publish(scope, ["thread"], {
			threadId,
			threadState: state,
			messageId,
			reactScope,
			...(reactingMessageId ? { reactingMessageId } : {}),
			threadNotify: notify,
			// The org has connected Linear: only then the thread offers to link an issue (ADR-0037 decision 15).
			...(linear ? { linearConnected: "true" } : {}),
			// A handoff is made in a channel's thread: the agent asked can't read a direct conversation.
			...(inChannel ? { threadInChannel: "true" } : {}),
			closePath,
			panelPath,
			...(panelWide ? { panelWide: "true" } : {}),
			listScope,
			previousPath,
			nextPath,
			firstPath,
			lastPath,
		});
	}, [
		actions,
		scope,
		threadId,
		state,
		messageId,
		reactScope,
		reactingMessageId,
		notify,
		linear,
		inChannel,
		closePath,
		panelPath,
		panelWide,
		listScope,
		previousPath,
		nextPath,
		firstPath,
		lastPath,
	]);
	useEffect(
		() => () => {
			void scopes.end(scope);
			void scopes.end(messageFocusScope(threadId));
			void scopes.end(reactScope);
		},
		[scopes, scope, threadId, reactScope],
	);
	useEffect(() => {
		if (!inView || unread === 0 || cursor === null) {
			return;
		}
		void actions.runById("thread.markRead", contextOf({ threadId, upToSeq: String(cursor) }));
		void actions.runById("notifications.closeThread", contextOf({ threadId }));
	}, [actions, inView, unread, cursor, threadId]);
}
