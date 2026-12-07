import { type CommandHandler, defineCommand } from "./command";

/** Local command: go to a path of the app (a space, a thread, a page). Navigation actions create this one. */
export const NavigateCommand = defineCommand<
	{ readonly path: string; readonly replace?: boolean },
	void
>("navigate", "local");

/**
 * `navigate` is the router's; the handler only calls it, it changes no state of its own. `replace` takes the place of
 * the current history entry (a link that only resolves to another path must not trap the back button).
 */
export function createNavigateHandler(
	navigate: (path: string, replace: boolean) => void,
): CommandHandler<ReturnType<typeof NavigateCommand>> {
	return (command) => {
		navigate(command.payload.path, command.payload.replace === true);
	};
}
