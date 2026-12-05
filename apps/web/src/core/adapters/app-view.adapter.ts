// Whether the person is looking at the app (tab visible and window focused), reported into the store. Only this
// adapter listens to the page's focus and visibility (ADR-0018).
import type { UnknownAction } from "@reduxjs/toolkit";
import { appViewChanged } from "../store/app-view.slice";

/** The parts of the page the adapter listens to. */
export interface AppViewPage {
	readonly visibilityState: DocumentVisibilityState;
	hasFocus(): boolean;
	/** Calls back when the tab's visibility or the window's focus may have changed; returns how to stop. */
	onChange(callback: () => void): () => void;
}

export function browserAppViewPage(): AppViewPage {
	return {
		get visibilityState() {
			return document.visibilityState;
		},
		hasFocus: () => document.hasFocus(),
		onChange(callback) {
			window.addEventListener("focus", callback);
			window.addEventListener("blur", callback);
			document.addEventListener("visibilitychange", callback);
			return () => {
				window.removeEventListener("focus", callback);
				window.removeEventListener("blur", callback);
				document.removeEventListener("visibilitychange", callback);
			};
		},
	};
}

/** Reports whether the app is in view now and whenever that changes. Returns how to stop. */
export function startAppViewAdapter(
	dispatch: (action: UnknownAction) => void,
	page: AppViewPage = browserAppViewPage(),
	now: () => number = Date.now,
): () => void {
	let last: boolean | null = null;
	const report = () => {
		const inView = page.visibilityState === "visible" && page.hasFocus();
		if (inView !== last) {
			last = inView;
			dispatch(appViewChanged({ inView, at: now() }));
		}
	};
	report();
	return page.onChange(report);
}
