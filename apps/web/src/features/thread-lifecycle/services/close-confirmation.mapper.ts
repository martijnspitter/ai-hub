import type { CommandViewData } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import type { CloseConfirmation } from "../types/thread-lifecycle.types";

/** The id of the command centre view that asks the confirmation (`defineCommandView` in the feature). */
export const closeConfirmViewId = "thread.closeConfirm";

export interface CloseConfirmationViewModel {
	readonly threadId: string;
	readonly intent: string;
	/** "1 question for you is still open: answer it, or close anyway". */
	readonly message: string;
	readonly questions: readonly string[];
	readonly confirmLabel: string;
	readonly keepLabel: string;
}

export function toCloseConfirmationViewModel(
	confirmation: CloseConfirmation,
): CloseConfirmationViewModel {
	const count = confirmation.asks.length;
	const archive = confirmation.intent === "archive";
	const key = archive
		? count === 1
			? "threadLifecycle.confirm.archive.one"
			: "threadLifecycle.confirm.archive.other"
		: count === 1
			? "threadLifecycle.confirm.close.one"
			: "threadLifecycle.confirm.close.other";
	return {
		threadId: confirmation.threadId,
		intent: confirmation.intent,
		message: translate(key, { count }),
		questions: confirmation.asks.map((ask) => ask.question),
		confirmLabel: translate(
			archive ? "threadLifecycle.archiveAnyway" : "threadLifecycle.closeAnyway",
		),
		keepLabel: translate("threadLifecycle.keepOpen"),
	};
}

/** The rows of the command centre's confirmation: close (or archive) anyway, or keep it open. */
export function toCloseConfirmViewData(confirmation: CloseConfirmation | null): CommandViewData {
	if (!confirmation) {
		return { state: "ready", items: [] };
	}
	const model = toCloseConfirmationViewModel(confirmation);
	const data = { threadId: model.threadId, intent: model.intent };
	return {
		state: "ready",
		items: [
			{
				id: "confirm",
				label: model.confirmLabel,
				hint: model.message,
				actions: {
					primary: { actionId: "thread.confirm", data, label: "actions.thread.confirmClose" },
				},
				detail: { message: model.message, questions: model.questions.join("\n") },
			},
			{
				id: "keep",
				label: model.keepLabel,
				actions: {
					primary: {
						actionId: "thread.keepOpen",
						data: { threadId: model.threadId },
						label: "actions.thread.keepOpen",
					},
				},
				detail: { message: model.message, questions: model.questions.join("\n") },
			},
		],
	};
}
