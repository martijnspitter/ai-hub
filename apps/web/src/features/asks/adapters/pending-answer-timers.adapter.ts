// The undo window of an answer (#292): a timer per ask. Only this adapter owns timers and listens to `pagehide`
// (ADR-0018). Nothing here talks to the hub: when the window ends (or is cut short) it calls what it was given.

/** How long Undo works before the answer is sent. */
export const undoWindowMs = 5000;

export interface IPendingAnswerTimers {
	/** Calls `send` after `ms`; a second schedule for the same ask replaces the first. */
	schedule(askId: string, ms: number, send: () => void): void;
	/** Cancels the ask's timer; false when none waits. */
	cancel(askId: string): boolean;
	/** Cancels the timer of the answer given last and returns its ask; null when none waits. */
	cancelLatest(): string | null;
	/** Ends the ask's window now: sends at once. */
	flush(askId: string): void;
	/** Ends every window now (the page is going away). */
	flushAll(): void;
}

export interface PageHideTarget {
	addEventListener(type: "pagehide", listener: () => void): void;
}

interface Waiting {
	readonly timer: ReturnType<typeof setTimeout>;
	readonly send: () => void;
}

/** `target`: where `pagehide` comes from (the window); sends what still waits, best effort (the request may not finish). */
export function createPendingAnswerTimers(
	target: PageHideTarget | null = typeof window === "undefined" ? null : window,
): IPendingAnswerTimers {
	// A Map keeps insertion order: the last key is the latest answer.
	const waiting = new Map<string, Waiting>();
	const fire = (askId: string) => {
		const entry = waiting.get(askId);
		if (entry) {
			clearTimeout(entry.timer);
			waiting.delete(askId);
			entry.send();
		}
	};
	const timers: IPendingAnswerTimers = {
		schedule(askId, ms, send) {
			const before = waiting.get(askId);
			if (before) {
				clearTimeout(before.timer);
				waiting.delete(askId);
			}
			waiting.set(askId, { timer: setTimeout(() => fire(askId), ms), send });
		},
		cancel(askId) {
			const entry = waiting.get(askId);
			if (!entry) {
				return false;
			}
			clearTimeout(entry.timer);
			waiting.delete(askId);
			return true;
		},
		cancelLatest() {
			const askId = [...waiting.keys()].at(-1) ?? null;
			if (askId !== null) {
				timers.cancel(askId);
			}
			return askId;
		},
		flush: fire,
		flushAll() {
			for (const askId of [...waiting.keys()]) {
				fire(askId);
			}
		},
	};
	target?.addEventListener("pagehide", () => timers.flushAll());
	return timers;
}
