import { useInjected } from "@/core/di/use-injected";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import { useNoticesRepository } from "../repositories/use-notices.repository";
import { NoticeServiceToken } from "../services/notice.service";

export interface NoticeViewModel {
	readonly id: string;
	readonly message: string;
	readonly hint: string | null;
}

/** Failed commands, as raised by the problem middleware. Known problem codes get translated copy (ADR-0019). */
export function useNotices() {
	const service = useInjected(NoticeServiceToken);
	const notices = useNoticesRepository();
	const items: readonly NoticeViewModel[] = notices.map(({ id, failure }) => {
		const key = `problem.${failure.code}`;
		return {
			id,
			message: isTranslationKey(key) ? translate(key) : failure.title,
			hint: failure.hint ?? null,
		};
	});
	return {
		viewModel: { items },
		handlers: { onDismiss: (noticeId: string) => service.dismiss(noticeId) },
	};
}
