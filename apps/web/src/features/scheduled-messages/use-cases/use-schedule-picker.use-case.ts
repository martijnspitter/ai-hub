import type { FormEvent } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useLayoutRepository } from "@/core/repositories/use-layout.repository";
import { useScheduleDraftRepository } from "../repositories/use-schedule-draft.repository";
import {
	pickerProblemOf,
	refusalOfFailure,
	toSchedulePickerViewModel,
} from "../services/schedule-picker.mapper";
import { sendAtOf } from "../services/schedule-time.mapper";
import { ScheduledMessagesServiceToken } from "../services/scheduled-messages.service";
import {
	type ConfirmSchedule,
	emptyScheduleDraft,
	type ScheduleChoiceId,
	type ScheduleDraft,
} from "../types/scheduled-message.types";

export interface SchedulePickerProps {
	/** The view scope that owns this picker's draft (a composer's, the Scheduled list's). */
	readonly scope: string;
	/** Goes on with the chosen time (RFC 3339), and the text when it is being edited: the caller runs its action. */
	readonly onConfirm: ConfirmSchedule;
}

/**
 * The time picker of Send later, edit and reschedule (#309): a dialog (on a phone a sheet) with quick choices and "At…".
 * What is chosen is a draft in the picker's view scope; the button checks the time (a minute to 30 days ahead, in the
 * viewer's time zone) and hands it to the caller, which runs the action. A refusal stays in the dialog.
 */
export function useSchedulePicker({ scope, onConfirm }: SchedulePickerProps) {
	const service = useInjected(ScheduledMessagesServiceToken);
	const { narrow } = useLayoutRepository();
	const draft = useScheduleDraftRepository(scope);

	const change = (next: Partial<ScheduleDraft>) => void service.changeDraft(scope, next);
	// Typing or choosing clears the hub's last refusal: it was about what was chosen before.
	const edit = (next: Partial<ScheduleDraft>) => change({ refusal: "", ...next });

	const submit = async () => {
		const now = Date.now();
		const sendAt = sendAtOf(draft, now);
		if (pickerProblemOf(draft, now) !== "" || sendAt === null) {
			change({ tried: true, refusal: "" });
			return;
		}
		change({ sending: true, refusal: "" });
		const result = await onConfirm({ sendAt: new Date(sendAt).toISOString(), body: draft.body });
		if (result?.ok) {
			change(emptyScheduleDraft);
		} else {
			change({
				sending: false,
				refusal: result ? refusalOfFailure(result.failure) : translate("scheduled.error.refused"),
			});
		}
	};

	return {
		viewModel: {
			open: draft.open,
			sheet: narrow,
			closeLabel: translate("scheduled.picker.close"),
			picker: toSchedulePickerViewModel(draft, Date.now()),
		},
		handlers: {
			onChoose: (id: ScheduleChoiceId) => edit({ choice: id }),
			onDateChange: (value: string) => edit({ choice: "custom", date: value }),
			onTimeChange: (value: string) => edit({ choice: "custom", time: value }),
			onBodyChange: (value: string) => edit({ body: value }),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				// The dialog is a portal, but React still bubbles its events to the composer's form: that submit sends.
				event.stopPropagation();
				void submit();
			},
			onCancel: () => change({ open: false, sending: false, tried: false, refusal: "" }),
			onOpenChange: (open: boolean) => {
				if (!open) {
					change({ open: false, sending: false, tried: false, refusal: "" });
				}
			},
		},
	};
}
