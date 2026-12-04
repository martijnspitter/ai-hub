import type { ThemePreference } from "@/shared/design/theme-preference";

export type { ThemePreference };

/** One choice in the theme picker. */
export interface ThemeOptionViewModel {
	readonly preference: ThemePreference;
	readonly label: string;
	readonly selected: boolean;
}
