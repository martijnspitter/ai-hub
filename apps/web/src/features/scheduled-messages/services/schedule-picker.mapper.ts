import type { CommandFailure } from "@/core/commands/command";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import type { ScheduleDraft, SchedulePickerViewModel } from "../types/scheduled-message.types";
import { choicesOf, sendAtOf, timeProblemOf, viewerTimeZone, whenOf } from "./schedule-time.mapper";

/** What the picker's dialog draws for a draft: choices, the chosen time in words, what is wrong, the buttons' words. */
export function toSchedulePickerViewModel(
	draft: ScheduleDraft,
	now: number,
): SchedulePickerViewModel {
	const editing = draft.mode === "edit";
	const at = sendAtOf(draft, now);
	const problem = timeProblemOf(draft, now);
	// Nothing is said about what is missing until the button was pressed; a time that can never work shows at once.
	const timeError = draft.tried || (at !== null && problem !== "") ? problem : "";
	const bodyEmpty = editing && draft.body.trim() === "";
	return {
		mode: draft.mode,
		title: translate(`scheduled.picker.title.${draft.mode}` as const),
		description: translate(`scheduled.picker.description.${draft.mode}` as const, {
			where: draft.where,
		}),
		showBody: editing,
		body: draft.body,
		bodyError: draft.tried && bodyEmpty ? translate("scheduled.error.empty") : "",
		choices: choicesOf(draft, now),
		customSelected: draft.choice === "custom",
		date: draft.date,
		time: draft.time,
		preview:
			at !== null && problem === ""
				? translate("scheduled.picker.preview", { when: whenOf(at, now) })
				: "",
		error: draft.refusal !== "" ? draft.refusal : timeError,
		zone: translate("scheduled.picker.zone", { zone: viewerTimeZone() }),
		submitLabel: translate(`scheduled.picker.submit.${draft.mode}` as const),
		sending: draft.sending,
	};
}

/** Whether the picker may go on: a usable time and, when editing, a text. */
export function pickerProblemOf(draft: ScheduleDraft, now: number): string {
	if (draft.mode === "edit" && draft.body.trim() === "") {
		return translate("scheduled.error.empty");
	}
	return timeProblemOf(draft, now);
}

/** Why the hub refused, in our words for the codes we know (`problem.<code>`), else in its own: what to do, else what went wrong. */
export function refusalOfFailure(failure: CommandFailure): string {
	const key = `problem.${failure.code}`;
	return isTranslationKey(key) ? translate(key) : (failure.hint ?? failure.detail ?? failure.title);
}
