import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { useNoticesRepository } from "../repositories/use-notices.repository";

export interface NoticeViewModel {
	readonly id: string;
	readonly message: string;
	readonly hint: string | null;
	readonly tone: "danger" | "success";
}

/** Failed commands, as raised by the problem middleware. Known problem codes get translated copy (ADR-0019). */
export function useNotices() {
	const actions = useInjected(ActionServiceToken);
	const notices = useNoticesRepository();
	const items: readonly NoticeViewModel[] = notices.map(({ id, failure, tone }) => {
		const key = `problem.${failure.code}`;
		return {
			id,
			message: isTranslationKey(key) ? translate(key) : failure.title,
			hint: failure.hint ?? null,
			tone,
		};
	});
	return {
		viewModel: { items },
		handlers: {
			onDismiss: (noticeId: string) =>
				void actions.runById("notice.dismiss", contextOf({ noticeId })),
		},
	};
}
