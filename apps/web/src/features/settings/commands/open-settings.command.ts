import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { settingsEntered } from "../store/settings.slice";

/**
 * Local command: opens a section of Settings (`section`, empty: Profile). Coming from a page outside Settings, it
 * remembers that page so "Back to app" leads there again; moving between sections keeps what was remembered.
 */
export const OpenSettingsCommand = defineCommand<{ readonly section: string }, void>(
	"open_settings",
	"local",
);

export function isSettingsPath(path: string): boolean {
	return path === "/settings" || path.startsWith("/settings/");
}

/** Where `withThenOpen` leads: the section's page. */
export function settingsPathOf(section: string): string {
	return `/settings/${encodeURIComponent(section || "profile")}`;
}

/** `currentPath` is the router's: the handler changes no state but the page to return to. Opening is `thenOpen`. */
export function createOpenSettingsHandler(
	currentPath: () => string,
): CommandHandler<ReturnType<typeof OpenSettingsCommand>> {
	return (_command, { dispatch }) => {
		const from = currentPath();
		if (!isSettingsPath(from)) {
			dispatch(settingsEntered({ returnTo: from }));
		}
	};
}
