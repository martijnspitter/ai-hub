// Opening a page outside the app in a new tab. Only this adapter touches `window.open` (ADR-0018).
export interface IWindowAdapter {
	/** Opens `url` in a new tab, with no access to this page (`noopener`) and no referrer. */
	openTab(url: string): void;
}

export function createWindowAdapter(
	open: (url: string, target: string, features: string) => unknown = (url, target, features) =>
		window.open(url, target, features),
): IWindowAdapter {
	return {
		openTab(url) {
			open(url, "_blank", "noopener,noreferrer");
		},
	};
}
