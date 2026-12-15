/** `pending` waits for its time; `sending` is due and the hub is posting it; `failed` was not posted and waits to be cancelled. */
type ScheduledRowState = "pending" | "sending" | "failed";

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
	/** `in 2 h`, or "Sending…" once due; empty for one that failed. */
	readonly relative: string;
	readonly state: ScheduledRowState;
	/** Why it was not posted, in plain words; empty unless it failed. */
	readonly failure: string;
}

export interface ScheduledRowHandlers {
	readonly onEdit: (id: string) => void;
	readonly onReschedule: (id: string) => void;
	readonly onSendNow: (id: string) => void;
	/** Asks first: cancelling erases the text. */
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

/** The question before a cancel: names what would be erased. */
export interface ScheduledCancelDialogViewModel {
	readonly open: boolean;
	readonly title: string;
	readonly description: string;
}
