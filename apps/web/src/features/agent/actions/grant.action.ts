import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { RevokeWakeGrantCommand } from "../commands/revoke-wake-grant.command";

/**
 * `grant.choose` opens the command centre in the `agent.grants` view (#450); its `↵`, and `shift+x` on a selected grant
 * on the agent page, are `grant.revoke` (`grantId`): the sender's next follow-up asks you again.
 */
export const grantActions = [
	defineAction({
		id: "grant.choose",
		group: "agent",
		label: "actions.grant.choose",
		where: "global",
		command: () => OpenCommandViewCommand({ view: "agent.grants" }),
	}),
	defineAction({
		id: "grant.revoke",
		group: "agent",
		label: "actions.grant.revoke",
		where: "grant",
		keybinding: "shift+x",
		command: ({ data }) =>
			data.grantId ? RevokeWakeGrantCommand({ grantId: data.grantId }) : null,
	}),
];
