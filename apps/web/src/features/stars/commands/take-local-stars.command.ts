import type { IUiPrefsAdapter } from "@/core/adapters/ui-prefs.adapter";
import { type CommandHandler, defineCommand } from "@/core/commands/command";

/**
 * Local command: reads the stars this browser kept before they lived on the hub, and drops them from its preferences,
 * so the move happens once. Resolves to the starred ids (or channel names, for the oldest entries); nothing is stored.
 */
export const TakeLocalStarsCommand = defineCommand<void, readonly string[]>(
	"take_local_stars",
	"local",
);

export function createTakeLocalStarsHandler(
	prefs: IUiPrefsAdapter,
): CommandHandler<ReturnType<typeof TakeLocalStarsCommand>> {
	return () => prefs.takeStars();
}
