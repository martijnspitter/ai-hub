// Reloading the page. Only this adapter touches `location` (ADR-0018).

export interface IReloadAdapter {
	/** Loads the page again, which loads the web app the hub serves now. */
	reload(): void;
}

export function createReloadAdapter(
	location: Pick<Location, "reload"> | undefined = typeof window === "undefined"
		? undefined
		: window.location,
): IReloadAdapter {
	return { reload: () => location?.reload() };
}
