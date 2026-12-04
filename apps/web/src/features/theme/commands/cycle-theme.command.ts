import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { nextThemePreference } from "@/shared/design/theme-preference";
import type { IThemeAdapter } from "../adapters/theme.adapter";
import { themeChanged } from "../store/theme.slice";
import type { ThemePreference } from "../types/theme.types";

/** Local command: moves to the next theme (system, light, dark, high contrast, system…). */
export const CycleThemeCommand = defineCommand<void, ThemePreference>("cycle_theme", "local");

export function createCycleThemeHandler(
	theme: IThemeAdapter,
): CommandHandler<ReturnType<typeof CycleThemeCommand>> {
	return (_command, { dispatch }) => {
		const preference = nextThemePreference(theme.read());
		theme.write(preference);
		dispatch(themeChanged(preference));
		return preference;
	};
}
