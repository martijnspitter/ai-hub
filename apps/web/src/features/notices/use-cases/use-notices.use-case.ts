import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { type Notice, useNoticesRepository } from "../repositories/use-notices.repository";
import { remedyOf } from "../services/notice-remedy.mapper";

interface NoticeViewModel {
	readonly id: string;
	readonly message: string;
	readonly hint: string | null;
	readonly tone: "danger" | "success";
	readonly action: { readonly label: string } | null;
}

/** Failed commands, as raised by the problem middleware. Known problem codes get translated copy (ADR-0019). */
export function useNotices() {
	const actions = useInjected(ActionServiceToken);
	const notices = useNoticesRepository();
	// What a notice offers: the action it was raised with, else what its problem code has as a remedy.
	const actionOf = (notice: Notice) => notice.action ?? remedyOf(notice.failure.code);
	const items: readonly NoticeViewModel[] = notices.map((notice) => {
		const { id, failure, tone } = notice;
		const key = `problem.${failure.code}`;
		const action = actionOf(notice);
		return {
			id,
			message: isTranslationKey(key) ? translate(key) : failure.title,
			hint: failure.hint ?? null,
			tone,
			action: action ? { label: action.label } : null,
		};
	});
	return {
		viewModel: { items },
		handlers: {
			onAction: (noticeId: string) => {
				const notice = notices.find((n) => n.id === noticeId);
				const action = notice ? actionOf(notice) : null;
				if (action) {
					void actions.runById(action.actionId, contextOf(action.data));
				}
			},
			onDismiss: (noticeId: string) =>
				void actions.runById("notice.dismiss", contextOf({ noticeId })),
		},
	};
}
