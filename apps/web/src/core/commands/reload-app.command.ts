import type { IReloadAdapter } from "../adapters/reload.adapter";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: loads the page again, to run the web app the hub serves now. Never sent by itself. */
export const ReloadAppCommand = defineCommand<void, void>("reload_app", "local");

/** The page is not state: the handler dispatches nothing. */
export function createReloadAppHandler(
	reload: IReloadAdapter,
): CommandHandler<ReturnType<typeof ReloadAppCommand>> {
	return () => reload.reload();
}
