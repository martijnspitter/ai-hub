import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useAskConfirmationRepository } from "../repositories/use-ask-confirmation.repository";
import { useInboxRepository } from "../repositories/use-inbox.repository";
import { toAskSelection, toInboxItemViewModel } from "../services/inbox.mapper";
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
			// The item with focus is the selected one: its ask's actions (approve, deny) apply while it is.
			onSelect: (itemId: string | null) => {
				const item = itemViewModels.find((candidate) => candidate.id === itemId);
				void actions.publish(
					scope,
					item?.ask ? ["ask"] : [],
					item ? toAskSelection(item, scope) : {},
				);
			},
			onDone: (itemId: string) => service.complete([itemId]),
			onAnswer: (itemId: string, askId: string, answer: string, confirm: boolean) => {
				if (confirm) {
					void service.changeConfirmation(scope, { itemId, askId, answer });
					return;
				}
				void service.changeConfirmation(scope, null);
				void service.answer(itemId, askId, answer);
			},
			onConfirmAnswer: () => {
				if (confirming?.itemId) {
					void service.changeConfirmation(scope, null);
					void service.answer(confirming.itemId, confirming.askId, confirming.answer);
				}
			},
			onCancelAnswer: () => void service.changeConfirmation(scope, null),
		},
	};
}
