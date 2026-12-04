import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { toThemePreference } from "@/shared/design/theme-preference";
import type { IThemeAdapter } from "../adapters/theme.adapter";
import { themeChanged } from "../store/theme.slice";
import type { ThemePreference } from "../types/theme.types";

/** Local command: remembers and applies a theme (`system`, `light`, `dark`, `high-contrast`; anything else is `system`). */
export const SetThemeCommand = defineCommand<{ readonly preference: string }, ThemePreference>(
	"set_theme",
	"local",
);

export function createSetThemeHandler(
	theme: IThemeAdapter,
): CommandHandler<ReturnType<typeof SetThemeCommand>> {
	return (command, { dispatch }) => {
		const preference = toThemePreference(command.payload.preference);
		theme.write(preference);
		dispatch(themeChanged(preference));
		return preference;
	};
}
