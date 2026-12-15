import type { FormEvent } from "react";
import type { CommandResult } from "@/core/commands/command";

/** Where a scheduled message goes: a thread of a channel or a direct conversation, or a new one. */
interface ScheduledTarget {
	readonly kind: "channel" | "direct";
	/** The channel's or the direct conversation's id. */
	readonly spaceId: string;
	/** The thread it replies in; null starts a new thread. */
	readonly threadId: string | null;
	/** Where, as the list says it: `#dev`, `Anna`. */
	readonly where: string;
	/** The thread's title (its first line) for a reply; empty for a new thread. */
	readonly threadTitle: string;
}

/**
 * `pending` waits for its time; `sending` is due and the hub is posting it (it leaves the list when `message.posted`
 * arrives). Cancelled, edited-away and sent messages are not in the list.
 */
type ScheduledState = "pending" | "sending";

/** A message written now and posted by the hub later, as its author (#309). Only its author sees it. */
export interface ScheduledMessage {
	/** `sch_…` */
	readonly id: string;
	readonly target: ScheduledTarget;
	readonly body: string;
	/** When the hub posts it, RFC 3339 UTC. */
	readonly sendAt: string;
	readonly state: ScheduledState;
}

/** What scheduling needs: where, what and when. */
export interface ScheduleInput {
	readonly target: ScheduledTarget;
	readonly body: string;
	readonly sendAt: string;
}

/** What an edit changes: the text, the time, or both. */
export interface EditScheduledInput {
	readonly id: string;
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

/** One line of the Scheduled list. */
export interface ScheduledRowViewModel {
	readonly id: string;
	/** Where it goes: `#dev` or `Anna`, with the thread's title for a reply (or "New thread"). */
	readonly where: string;
	readonly thread: string;
	/** The first lines of its text. */
	readonly snippet: string;
	/** When it goes out in words (`Today at 15:02`), and as a machine-readable `datetime`. */
	readonly when: string;
	readonly datetime: string;
	/** `in 2 h`, or "Sending…" once due. */
	readonly relative: string;
	readonly sending: boolean;
}

export interface ScheduledRowHandlers {
	readonly onEdit: (id: string) => void;
	readonly onReschedule: (id: string) => void;
	readonly onSendNow: (id: string) => void;
	readonly onCancel: (id: string) => void;
	readonly onSelect: (id: string) => void;
}

/** The Scheduled list's state: loading, failed (with a retry), empty, or its rows. */
export interface ScheduledListViewModel {
	readonly state: "loading" | "failed" | "empty" | "ready";
	readonly rows: readonly ScheduledRowViewModel[];
	readonly selectedId: string | null;
	readonly count: string;
}

/**
 * What goes on when the picker's button is pressed: the chosen time (RFC 3339) and, when editing, the text. The caller
 * (a composer, the Scheduled list) runs its action; null means no action could run.
 */
export type ConfirmSchedule = (input: {
	readonly sendAt: string;
	readonly body: string;
}) => Promise<CommandResult<unknown> | null>;
