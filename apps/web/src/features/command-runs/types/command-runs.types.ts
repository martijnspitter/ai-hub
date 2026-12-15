import type { Message } from "@/features/channels";
import type { CommandResultViewModel } from "@/features/command-results";
import type { Invocation } from "@/features/extensions";

/** What a result card needs to know of its thread: its messages and runs (is there a newer run?), and a phone. */
export interface ResultCardContext {
	readonly messages: readonly Message[];
	readonly invocations: readonly Invocation[];
	readonly narrow: boolean;
}

/** A run without its result yet, as its frame: queued, running, or failed (with what Run again sends). */
export interface PendingRunViewModel {
	readonly result: CommandResultViewModel;
	/** Run again's action context; null while it is queued or running. */
	readonly runAgain: Readonly<Record<string, string>> | null;
}
