// A theme switch is instant (#692, docs/design/04 §8). Links and buttons fade their colour on hover (`styles.css`), and
// a colour they inherit fades too, so without this a theme switch left them in the old theme's colours for 160ms: the
// active sidebar row, `ink` on `selected`, read grey on grey right after a switch to dark. This holds every transition
// (`data-theme-switching` on <html>, `styles.css`) from the moment the theme changes until the page has painted it.
// It watches the theme itself, so a switch through the picker, the OS (`system`) or a script is held alike.

/** What the adapter needs from the page. */
export interface ThemeSwitchPage {
	/** Calls back when the theme may have changed: `data-theme` on <html>, or the OS's colour scheme or contrast. Returns how to stop. */
	onThemeChange(callback: () => void): () => void;
	/** Holds every transition, or lets them run again. */
	setHolding(holding: boolean): void;
	/** Calls back once the page has painted what it shows now. */
	afterPaint(callback: () => void): void;
}

/** The media queries `system` follows (`tokens.generated.css`). */
const systemQueries = ["(prefers-color-scheme: dark)", "(prefers-contrast: more)"];

function browserPage(root: HTMLElement = document.documentElement): ThemeSwitchPage {
	return {
		onThemeChange(callback) {
			// A MutationObserver calls back before the next style update, so the hold is in place before anything fades.
			const observer = new MutationObserver(callback);
			observer.observe(root, { attributes: true, attributeFilter: ["data-theme"] });
			const lists = systemQueries.map((query) => window.matchMedia(query));
			for (const list of lists) {
				list.addEventListener("change", callback);
			}
			return () => {
				observer.disconnect();
				for (const list of lists) {
					list.removeEventListener("change", callback);
				}
			};
		},
		setHolding(holding) {
			if (holding) {
				root.dataset.themeSwitching = "";
			} else {
				delete root.dataset.themeSwitching;
			}
		},
		afterPaint(callback) {
			// The first frame paints the new theme with transitions held; the second runs after that paint.
			requestAnimationFrame(() => requestAnimationFrame(callback));
		},
	};
}

/** Holds every transition while the theme changes, from now on. Returns how to stop. */
export function startThemeSwitchAdapter(page: ThemeSwitchPage = browserPage()): () => void {
	let holding = false;
	return page.onThemeChange(() => {
		if (holding) {
			return;
		}
		holding = true;
		page.setHolding(true);
		page.afterPaint(() => {
			holding = false;
			page.setHolding(false);
		});
	});
}
