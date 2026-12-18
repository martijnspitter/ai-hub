import { diffsAvailable } from "../adapters/availability.adapter";

/** Whether the web offers the diff view (#443): the dev server and the e2e build, until the hub's API is wired. */
export function useDiffsAvailableRepository(): boolean {
	return diffsAvailable;
}
