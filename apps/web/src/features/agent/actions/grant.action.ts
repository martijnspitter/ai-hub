import { defineAction } from "@/core/actions/action";
import { RevokeWakeGrantCommand } from "../commands/revoke-wake-grant.command";

/** `grant.revoke` ends one of your thread grants (`grantId`): the sender's next follow-up asks you again. */
export const grantActions = [
	defineAction({
		id: "grant.revoke",
		label: "actions.grant.revoke",
		where: "grant",
		keybinding: "shift+x",
		command: ({ data }) =>
			data.grantId ? RevokeWakeGrantCommand({ grantId: data.grantId }) : null,
	}),
];
