import { defineAction } from "@/core/actions/action";
import { ChangeAskContextCommand } from "../commands/change-ask-context.command";

/** What an agent handed over with an ask (#609): `space` on the selected ask opens or folds it (#621). */
export const askContextActions = [
	// "Show context" (#621): opens or closes what the asker handed over; `data.expanded` is how the card is now.
	defineAction({
		id: "ask.context",
		group: "inbox",
		label: "actions.ask.context",
		where: "ask",
		keybinding: "space",
		command: ({ data }) =>
			data.hasContext === "true" && data.askId
				? ChangeAskContextCommand({ askId: data.askId, expanded: data.expanded !== "true" })
				: null,
	}),
];
