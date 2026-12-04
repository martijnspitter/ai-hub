// The theme preference of this browser: remembered through the storage adapter (per browser, not per account) and
// applied to the page as `data-theme` on <html>. `system` leaves the attribute off so the OS decides. The same key and
// values are read by the inline script in index.html, which applies the choice before the first paint.
import type { IStorageAdapter } from "@/core/adapters/storage.adapter";
import { createToken } from "@/core/di/container";
import { type ThemePreference, toThemePreference } from "@/shared/design/theme-preference";

export interface IThemeAdapter {
	/** The stored preference (`system` when none, or an unknown one, is stored). */
	read(): ThemePreference;
	/** Stores the preference and applies it to the page. */
	write(preference: ThemePreference): void;
	/** Applies the stored preference (the page may have been rendered with another). */
	apply(): ThemePreference;
}

export const ThemeAdapterToken = createToken<IThemeAdapter>("ThemeAdapter");

const key = "theme";

/** The part of the document element the adapter sets. */
export interface ThemeTarget {
	readonly dataset: { theme?: string | undefined };
}

export function createThemeAdapter(
	storage: IStorageAdapter,
	target: ThemeTarget = document.documentElement,
): IThemeAdapter {
	const applyTo = (preference: ThemePreference) => {
		if (preference === "system") {
			delete target.dataset.theme;
		} else {
			target.dataset.theme = preference;
		}
	};
	return {
		read: () => toThemePreference(storage.get(key)),
		write(preference) {
			if (preference === "system") {
				storage.remove(key);
			} else {
				storage.set(key, preference);
			}
			applyTo(preference);
		},
		apply() {
			const preference = toThemePreference(storage.get(key));
			applyTo(preference);
			return preference;
		},
	};
}
