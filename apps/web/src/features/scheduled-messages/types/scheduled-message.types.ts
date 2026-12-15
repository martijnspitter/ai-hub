import type { FormEvent } from "react";
import type { CommandResult } from "@/core/commands/command";

/**
 * `pending` waits for its time; `failed` could not be posted (the hub says why) and stays until its author cancels it.
 * Cancelled and sent messages are not in the list.
 */
type ScheduledState = "pending" | "failed";

/** Why a scheduled message was not posted: the hub's problem code and its words, as `message.schedule_failed` says them. */
export interface ScheduledFailure {
	readonly code: string;
	readonly message: string;
}

/** A message written now and posted by the hub later, as its author (#309). Only its author sees it. */
export interface ScheduledMessage {
	/** `sch_…` */
	readonly id: string;
	/** The channel or direct conversation it goes to. */
	readonly spaceId: string;
	/** The thread it replies in; null starts a new thread. */
	readonly threadId: string | null;
	readonly body: string;
	/** When the hub posts it, RFC 3339 UTC. */
	readonly sendAt: string;
	/** 1 when scheduled, one more with every edit: the `If-Match` of an edit, and how a newer copy is told from an older. */
	readonly version: number;
	readonly state: ScheduledState;
	/** Set while `failed`. */
	readonly failure: ScheduledFailure | null;
}

/** What an edit changes: the text, the time, or both; `version` is the one it was read at (`If-Match`). */
export interface EditScheduledInput {
	readonly id: string;
	readonly version: number;
	readonly body?: string;
	readonly sendAt?: string;
}

/** The picker's quick choices, and `custom` ("At…": a date and a time). */
export type ScheduleChoiceId = "inOneHour" | "inThreeHours" | "tomorrow" | "monday" | "custom";

/** What the picker does: schedule a new message, edit one (text and time), or only move it. */
type ScheduleMode = "create" | "edit" | "reschedule";

/** What is chosen in one picker (by view scope), and whether it is open. */
export interface ScheduleDraft {
	readonly open: boolean;
	readonly mode: ScheduleMode;
	/** The message being edited or moved; empty when creating. */
	readonly scheduledId: string;
	/** The version of it the picker was opened at: the edit's `If-Match`. */
	readonly version: number;
	/** The text, shown only when editing. */
	readonly body: string;
	/** Where the message goes, as the list says it (`#dev`): the picker names it. */
	readonly where: string;
	readonly choice: ScheduleChoiceId | null;
	/** `YYYY-MM-DD` and `HH:MM` in the viewer's time zone, for "At…". */
	readonly date: string;
	readonly time: string;
	/** The button was pressed once: from then on what is wrong shows. */
	readonly tried: boolean;
	readonly sending: boolean;
	/** What the hub refused with, as it said it. */
	readonly refusal: string;
}

export const emptyScheduleDraft: ScheduleDraft = {
	open: false,
	mode: "create",
	scheduledId: "",
	version: 0,
	body: "",
	where: "",
	choice: null,
	date: "",
	time: "",
	tried: false,
	sending: false,
	refusal: "",
};

export interface ScheduleDraftChange {
	readonly scope: string;
	readonly change: Partial<ScheduleDraft>;
}

/** A cancel waiting for its confirmation: cancelling erases the text everywhere, with no undo. */
export interface ScheduledCancellation {
	readonly id: string;
	/** Where it was going, as the list says it (`#dev`), and its first line: what the dialog names. */
	readonly where: string;
	readonly snippet: string;
}

export interface ScheduledCancellationChange {
	readonly scope: string;
	/** `null` drops the question. */
	readonly cancellation: ScheduledCancellation | null;
}

// ---- view models ----

/** One way to pick the time. */
export interface ScheduleChoiceViewModel {
	readonly id: ScheduleChoiceId;
	readonly label: string;
	/** When it is, as a person reads it (`Tomorrow at 09:00`); empty for "At…". */
	readonly when: string;
	readonly selected: boolean;
}

/** The time picker (and, when editing, the text) as a dialog shows it. */
export interface SchedulePickerViewModel {
	readonly mode: ScheduleMode;
	readonly title: string;
	readonly description: string;
	/** Editing shows the message's text. */
	readonly showBody: boolean;
	readonly body: string;
	readonly bodyError: string;
	readonly choices: readonly ScheduleChoiceViewModel[];
	readonly customSelected: boolean;
	readonly date: string;
	readonly time: string;
	/** The chosen time in words, with the zone; empty until one is chosen. */
	readonly preview: string;
	/** What is wrong with the chosen time (or the hub's refusal); empty when nothing is. */
	readonly error: string;
	/** The viewer's time zone: "Times are in Europe/Amsterdam." */
	readonly zone: string;
	readonly submitLabel: string;
	readonly sending: boolean;
}

export interface SchedulePickerHandlers {
	readonly onChoose: (id: ScheduleChoiceId) => void;
	readonly onDateChange: (value: string) => void;
	readonly onTimeChange: (value: string) => void;
	readonly onBodyChange: (value: string) => void;
	readonly onSubmit: (event: FormEvent<HTMLFormElement>) => void;
	readonly onCancel: () => void;
}

/**
 * What goes on when the picker's button is pressed: the chosen time (RFC 3339) and, when editing, the text. The caller
 * (a composer, the Scheduled list) runs its action; null means no action could run.
 */
export type ConfirmSchedule = (input: {
	readonly sendAt: string;
	readonly body: string;
}) => Promise<CommandResult<unknown> | null>;
