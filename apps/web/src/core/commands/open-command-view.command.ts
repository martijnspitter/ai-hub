import { defineCommand } from "./command";

/**
 * Local command: open the command centre directly in a view (`commandCentre.open` with a view id): a keybinding, a
 * button or a deep link lands in `view` with `query` typed. The command centre's feature handles it; features that
 * only want to land there (search's `/`) create it without importing each other.
 */
export const OpenCommandViewCommand = defineCommand<
	{ readonly view: string; readonly query?: string },
	void
>("open_command_view", "local");
