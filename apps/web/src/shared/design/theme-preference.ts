// What a person picks: a theme, or `system` (follow the operating system between light and dark).
import { type ThemeId, themeIds } from "./tokens";

export const themePreferences = ["system", ...themeIds] as const;
export type ThemePreference = (typeof themePreferences)[number];

export function isThemePreference(value: unknown): value is ThemePreference {
	return (themePreferences as readonly unknown[]).includes(value);
}

/** The theme a stored or published value names; anything unknown is `system`. */
export function toThemePreference(value: unknown): ThemePreference {
	return isThemePreference(value) ? value : "system";
}

/** The next preference when cycling: system → light → dark → high contrast → system. */
export function nextThemePreference(current: ThemePreference): ThemePreference {
	const index = themePreferences.indexOf(current);
	return themePreferences[(index + 1) % themePreferences.length] ?? "system";
}

export type { ThemeId };
