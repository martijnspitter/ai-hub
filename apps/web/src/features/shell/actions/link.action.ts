import { defineAction } from "@/core/actions/action";
import { OpenLinkCommand } from "@/core/commands/open-link.command";

/** `link.open` opens a pull request, issue, comment or commit a message mentions (`url`) in a new tab. */
export const linkActions = [
	defineAction({
		id: "link.open",
		group: "navigation",
		label: "actions.link.open",
		where: "global",
		command: ({ data }) => (data.url ? OpenLinkCommand({ url: data.url }) : null),
	}),
];
