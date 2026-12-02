import { useEffect, useId } from "react";
import { useInjected } from "@/core/di/use-injected";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useAskConfirmationRepository } from "../repositories/use-ask-confirmation.repository";
import { useInboxRepository } from "../repositories/use-inbox.repository";
import { toInboxItemViewModel } from "../services/inbox.mapper";
import { InboxServiceToken } from "../services/inbox.service";

/**
 * Your inbox: what needs you, newest first. Open jumps to the thread; Done marks the item done; an ask is answered
 * with one of its answers (the hub decides who may answer).
 */
export function useInbox() {
	const service = useInjected(InboxServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const { items, loaded } = useInboxRepository();
	const confirming = useAskConfirmationRepository(scope);

	useEffect(() => {
		void service.load();
		return () => void scopes.end(scope);
	}, [service, scopes, scope]);

	return {
		viewModel: {
			items: items.map((record) => toInboxItemViewModel(record, confirming)),
			loaded,
			isEmpty: loaded && items.length === 0,
		},
		handlers: {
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
