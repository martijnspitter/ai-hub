import { translate } from "@/core/i18n/translate";
import type { ScheduledCancellation } from "@/features/scheduled-messages";
import type { ScheduledCancelDialogViewModel } from "../types/scheduled-list.types";

/** The question before a cancel: what would be erased, and that nothing brings it back. */
export function toCancelDialog(
	cancellation: ScheduledCancellation | null,
): ScheduledCancelDialogViewModel {
	return cancellation
		? {
				open: true,
				title: translate("scheduled.cancel.title"),
				description: translate("scheduled.cancel.description", {
					where: cancellation.where,
					snippet: cancellation.snippet,
				}),
			}
		: { open: false, title: "", description: "" };
}
