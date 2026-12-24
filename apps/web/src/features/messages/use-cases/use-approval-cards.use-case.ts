import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import {
	AsksServiceToken,
	useAskAnswerNotesRepository,
	useAskConfirmationRepository,
	useAskContextsRepository,
	useAskNotesRepository,
	useAskReads,
	usePendingAnswersByAskRepository,
} from "@/features/asks";
import type { CardContext } from "@/features/cards";
import { useChatMeRepository } from "@/features/direct-conversations";
import { useAskDetailsRepository } from "@/features/inbox";

/**
 * What the approval cards of the messages on screen need: what to draw them with (`askIds` are the asks they carry) and
 * what answering one does. `scope` is the view's: an answer waiting for its confirmation is kept there.
 */
export function useApprovalCards(scope: string, askIds: readonly string[]) {
	const askService = useInjected(AsksServiceToken);
	const actions = useInjected(ActionServiceToken);
	const { narrow } = useLayoutRepository();
	const me = useChatMeRepository();
	// An approval card's answer that can't be undone waits here for its confirmation (#90).
	const confirming = useAskConfirmationRepository(scope);
	const pendingAnswers = usePendingAnswersByAskRepository();
	const inboxDetails = useAskDetailsRepository();
	// The asks the inbox doesn't have (a deep link before it loaded, an answered ask) are read by id, once (#621).
	const readDetails = useAskReads([...new Set(askIds)].filter((id) => !(id in inboxDetails)));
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

	return {
		viewModel: cardContext,
		handlers: {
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
		},
	};
}
