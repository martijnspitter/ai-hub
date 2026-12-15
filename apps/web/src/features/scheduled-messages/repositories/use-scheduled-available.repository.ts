import { scheduledMessagesAvailable } from "../adapters/availability.adapter";

/** Whether the web offers Send later (see `availability.adapter.ts`): a build-time fact, read through here. */
export function useScheduledAvailableRepository(): boolean {
	return scheduledMessagesAvailable;
}
