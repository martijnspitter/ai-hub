// Reloading the page. Only this adapter touches `location` (ADR-0018).
import { createToken } from "../di/container";

export interface IReloadAdapter {
	/** Loads the page again, which loads the web app the hub serves now. */
	reload(): void;
}

export const ReloadAdapterToken = createToken<IReloadAdapter>("ReloadAdapter");

export function createReloadAdapter(
	location: Pick<Location, "reload"> | undefined = typeof window === "undefined"
		? undefined
		: window.location,
): IReloadAdapter {
	return { reload: () => location?.reload() };
}
