import { designsAvailable } from "../adapters/availability.adapter";

/** Whether the web offers designs (see `availability.adapter.ts`): a build-time fact, read through here. */
export function useDesignsAvailableRepository(): boolean {
	return designsAvailable;
}
