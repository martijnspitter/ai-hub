/** A question still open for you in a thread (`thread_has_open_asks`): the ask and its question on one line. */
export interface OpenAsk {
	readonly askId: string;
	readonly question: string;
}

type LifecycleIntent = "close" | "archive";

/**
 * Where a close or archive was started: the command centre (the confirmation is asked there too, #584) or a view
 * (the thread's own button or key; the thread shows it).
 */
type ConfirmationOrigin = "command-centre" | "view";

/** A close or archive the hub refused because asks are open for you: waits for "close anyway" or "keep it open". */
export interface CloseConfirmation {
	readonly threadId: string;
	readonly intent: LifecycleIntent;
	readonly asks: readonly OpenAsk[];
	readonly origin: ConfirmationOrigin;
}

export interface CloseConfirmationChange {
	readonly threadId: string;
	/** `dismiss`: kept open, nothing waits any more. `shown`: the command centre showed it; the thread shows it from now on. */
	readonly change: "dismiss" | "shown";
}

/** What a close or archive call carries: `anyway` repeats it with `open_asks: cancel`. */
export interface LifecyclePayload {
	readonly threadId: string;
	readonly anyway?: boolean;
	readonly origin?: ConfirmationOrigin;
}
