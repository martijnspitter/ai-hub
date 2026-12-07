import type { PushState } from "../types/notifications.types";

/** `hidden`: the hub sends no push (or it isn't known yet), so there is nothing to offer. */
export type PushStatus = "hidden" | "unsupported" | "blocked" | "off" | "on";

/** What Settings → Notifications shows for Web Push. */
export function toPushStatus(state: PushState): PushStatus {
	if (!state.loaded || !state.enabled) {
		return "hidden";
	}
	if (!state.supported) {
		return "unsupported";
	}
	if (state.subscriptionId !== null) {
		return "on";
	}
	return state.permission === "denied" ? "blocked" : "off";
}
