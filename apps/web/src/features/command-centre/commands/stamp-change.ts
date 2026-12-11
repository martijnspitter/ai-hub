import type { CommandCentreChange } from "../types/command-centre.types";

/** What the handlers stamp into a change so the reducer stays pure (#648): the time, and which views may be resumed. */
export interface ChangeStamp {
	readonly now: () => number;
	readonly resumable: () => readonly string[];
}

/** The change with the moment it happened and the views that survive a close (the reducer compares and drops). */
export function stampChange(change: CommandCentreChange, stamp: ChangeStamp): CommandCentreChange {
	return { ...change, at: stamp.now(), resumable: stamp.resumable() };
}
