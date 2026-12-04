import { type CommandHandler, defineCommand } from "./command";

/** Local command: go to a path of the app (a space, a thread, a page). Navigation actions create this one. */
export const NavigateCommand = defineCommand<{ readonly path: string }, void>("navigate", "local");

/** `navigate` is the router's; the handler only calls it, it changes no state of its own. */
export function createNavigateHandler(
	navigate: (path: string) => void,
): CommandHandler<ReturnType<typeof NavigateCommand>> {
	return (command) => {
		navigate(command.payload.path);
	};
}
