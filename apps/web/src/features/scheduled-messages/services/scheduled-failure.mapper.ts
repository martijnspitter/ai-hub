import { isTranslationKey, translate } from "@/core/i18n/translate";
import type { ScheduledFailure } from "../types/scheduled-message.types";

/**
 * Why a scheduled message was not posted, in plain words: ours for the codes the hub gives (`scheduled.failure.<code>`,
 * naming where it was going), the hub's own words for one we don't know, and a plain sentence when it gave none. The
 * Scheduled list and the inbox row both say it this way.
 */
export function failureWords(failure: ScheduledFailure, where: string): string {
	const key = `scheduled.failure.${failure.code}`;
	if (isTranslationKey(key)) {
		return translate(key, { where });
	}
	return failure.message || translate("scheduled.failure.unknown");
}
