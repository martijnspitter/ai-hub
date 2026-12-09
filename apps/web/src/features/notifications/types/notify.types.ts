import type { NotifyMode } from "@/features/channels";

/** The mute and follow menu of a channel or thread (#295): what the trigger says and the two entries. */
export interface NotifyViewModel {
	readonly mode: NotifyMode;
	/** "Notifications for this thread: muted": the trigger's accessible name. */
	readonly triggerLabel: string;
	/** What the mode means, as the trigger's tooltip. */
	readonly hint: string;
	readonly muteLabel: string;
	readonly followLabel: string;
	/** The keys that toggle them (empty where there are none). */
	readonly muteKeys: readonly string[];
	readonly followKeys: readonly string[];
}
