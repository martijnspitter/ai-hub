import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IThemeAdapter } from "../adapters/theme.adapter";
import { themeChanged } from "../store/theme.slice";

/** Local command: reads the browser's stored theme into the store (and makes sure the page wears it). */
export const LoadThemeCommand = defineCommand<void, void>("load_theme", "local");

export function createLoadThemeHandler(
	theme: IThemeAdapter,
): CommandHandler<ReturnType<typeof LoadThemeCommand>> {
	return (_command, { dispatch }) => {
		dispatch(themeChanged(theme.apply()));
	};
}
