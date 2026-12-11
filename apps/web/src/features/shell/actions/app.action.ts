import { defineAction } from "@/core/actions/action";
import { ReloadAppCommand } from "@/core/commands/reload-app.command";

/** `app.reload` loads the page again, to run the web app the hub serves now (#284). Never run by itself. */
export const appActions = [
	defineAction({
		id: "app.reload",
		group: "app",
		label: "actions.app.reload",
		where: "global",
		command: () => ReloadAppCommand(),
	}),
];
