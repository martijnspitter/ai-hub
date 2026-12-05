import { referenceFromUrl } from "@/shared/lib/references";
import type { IWindowAdapter } from "../adapters/window.adapter";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: opens a page outside the app (a pull request or issue a message mentions) in a new tab. */
export const OpenLinkCommand = defineCommand<{ readonly url: string }, void>("open_link", "local");

/**
 * A new tab is not state: the handler dispatches nothing. It opens only what the reference parser knows (an
 * allow-listed host), and the link it opens is rebuilt from the parsed parts, never the raw url.
 */
export function createOpenLinkHandler(
	window: IWindowAdapter,
): CommandHandler<ReturnType<typeof OpenLinkCommand>> {
	return (command) => {
		const reference = referenceFromUrl(command.payload.url);
		if (reference) {
			window.openTab(reference.url);
		}
	};
}
