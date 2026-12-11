import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { usePlace } from "@/core/actions/use-place";
import { useInjected } from "@/core/di/use-injected";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { useLoadStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useAskContextsRepository } from "@/features/asks";
import { useAskConfirmationRepository } from "../repositories/use-ask-confirmation.repository";
import { useAskNotesRepository } from "../repositories/use-ask-notes.repository";
import { useInboxRepository } from "../repositories/use-inbox.repository";
import { usePendingAnswersByAskRepository } from "../repositories/use-pending-answers.repository";
import { toInboxItemViewModel, toInboxRows } from "../services/inbox.mapper";
import { InboxServiceToken } from "../services/inbox.service";

/**
 * Your inbox: what needs you, newest first. Open jumps to the thread; Done marks the item done; an ask is answered
 * with one of its answers (the hub decides who may answer).
 */
export function useInbox() {
	const service = useInjected(InboxServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { items, loaded } = useInboxRepository();
	const load = useLoadStatusRepository(scope, "inbox");
	const confirming = useAskConfirmationRepository(scope);
	const pending = usePendingAnswersByAskRepository();
	const notes = useAskNotesRepository();
	const expanded = useAskContextsRepository();
	const { narrow } = useLayoutRepository();

	useEffect(() => {
		void scopes.track(scope, "inbox", () => service.load());
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	const itemViewModels = items.map((record) =>
		toInboxItemViewModel(record, confirming, pending, notes, { expanded, narrow }),
	);
	// The list and its selected item: `j`/`k`/`enter`, and the item's own actions (open, done, approve, deny).
	usePlace("inbox");
	const list = useListSelection(scope, toInboxRows(itemViewModels, scope));

	return {
		viewModel: {
			items: itemViewModels,
			loaded,
			// A refused or failed read shows in place of the list; a loaded list stays whatever a later read does.
			failed: !loaded && load === "failed",
			isEmpty: loaded && items.length === 0,
			selectedId: list.selectedId,
		},
		handlers: {
			...list.handlers,
			onRetry: () => void scopes.track(scope, "inbox", () => service.load()),
			onDone: (itemId: string) => void actions.runById("inbox.done", contextOf({ itemId })),
			onAnswer: (itemId: string, askId: string, answer: string, confirm: boolean, note = "") => {
				if (!confirm) {
					void service.changeConfirmation(scope, null);
				}
				void actions.runById(
					"ask.answer",
					contextOf({ itemId, askId, answer, confirm: String(confirm), scope, note }),
				);
			},
			onConfirmAnswer: () => {
				if (confirming?.itemId) {
					void service.changeConfirmation(scope, null);
					void actions.runById(
						"ask.answer",
						contextOf({
							itemId: confirming.itemId,
							askId: confirming.askId,
							answer: confirming.answer,
							confirm: "false",
							now: "true",
							note: confirming.note ?? "",
						}),
					);
				}
			},
			// "Add a note" (#406): the button is the `n` key's action; typing is a draft change.
			onOpenNote: (askId: string) =>
				void actions.runById("ask.note", contextOf({ askId, canNote: "true" })),
			onChangeNote: (askId: string, text: string) => void service.changeNote(askId, { text }),
			// "Show context" (#621): the button is `space`'s action; `expanded` is how the ask's context is now.
			onToggleContext: (askId: string, expanded: boolean) =>
				void actions.runById(
					"ask.context",
					contextOf({ askId, hasContext: "true", expanded: String(expanded) }),
				),
			onCancelAnswer: () => void service.changeConfirmation(scope, null),
		},
	};
}
