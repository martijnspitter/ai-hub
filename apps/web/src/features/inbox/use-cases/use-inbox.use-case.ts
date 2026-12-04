import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useAskConfirmationRepository } from "../repositories/use-ask-confirmation.repository";
import { useInboxRepository } from "../repositories/use-inbox.repository";
import { toAskSelection, toInboxItemViewModel, toItemSelection } from "../services/inbox.mapper";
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
	const confirming = useAskConfirmationRepository(scope);

	useEffect(() => {
		void service.load();
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	const itemViewModels = items.map((record) => toInboxItemViewModel(record, confirming));

	return {
		viewModel: {
			items: itemViewModels,
			loaded,
			isEmpty: loaded && items.length === 0,
		},
		handlers: {
			// The item with focus is the selected one: its actions (open, done) and its ask's (approve, deny) apply.
			onSelect: (itemId: string | null) => {
				const item = itemViewModels.find((candidate) => candidate.id === itemId);
				void actions.publish(
					scope,
					item ? (item.ask ? ["inbox-item", "ask"] : ["inbox-item"]) : [],
					item ? { ...toItemSelection(item), ...toAskSelection(item, scope) } : {},
				);
			},
			onDone: (itemId: string) => void actions.runById("inbox.done", contextOf({ itemId })),
			onAnswer: (itemId: string, askId: string, answer: string, confirm: boolean) => {
				if (!confirm) {
					void service.changeConfirmation(scope, null);
				}
				void actions.runById(
					"ask.answer",
					contextOf({ itemId, askId, answer, confirm: String(confirm), scope }),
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
						}),
					);
				}
			},
			onCancelAnswer: () => void service.changeConfirmation(scope, null),
		},
	};
}
