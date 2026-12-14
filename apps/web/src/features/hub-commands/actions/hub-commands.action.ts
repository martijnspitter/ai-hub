import { defineAction } from "@/core/actions/action";
import { ChangeWithdrawalCommand } from "../commands/change-withdrawal.command";
import { SetCommandEnabledCommand } from "../commands/set-command-enabled.command";
import { WithdrawExtensionCommand } from "../commands/withdraw-extension.command";

/**
 * The hub's own commands in Settings → Hub → Commands (#738). Admins only: the hub decides (`admin_required`), the page
 * only offers these to the ones it knows are admins. None has a key: they are a command's switch and an extension's
 * Withdraw button.
 *
 * - `hubCommands.setEnabled` (`extensionId`, `commandId`, `enabled`: "true" or "false") turns a command on or off for
 *   everyone, the default set's included.
 * - `hubCommands.askWithdraw` (`scope`, `extensionId`, `name`) asks to confirm a withdrawal; `hubCommands.cancelWithdraw`
 *   (`scope`) drops the question; `hubCommands.withdraw` (`extensionId`, `confirmed`) is the confirmation: without
 *   `confirmed` it is not available, so nothing withdraws without the question.
 */
export const hubCommandsActions = [
	defineAction({
		id: "hubCommands.setEnabled",
		group: "extensions",
		label: "actions.hubCommands.setEnabled",
		where: "global",
		command: ({ data }) =>
			data.extensionId && data.commandId && (data.enabled === "true" || data.enabled === "false")
				? SetCommandEnabledCommand({
						extensionId: data.extensionId,
						commandId: data.commandId,
						enabled: data.enabled === "true",
					})
				: null,
	}),
	defineAction({
		id: "hubCommands.askWithdraw",
		group: "extensions",
		label: "actions.hubCommands.askWithdraw",
		where: "global",
		command: ({ data }) =>
			data.scope && data.extensionId
				? ChangeWithdrawalCommand({
						scope: data.scope,
						withdrawal: { extensionId: data.extensionId, name: data.name ?? data.extensionId },
					})
				: null,
	}),
	defineAction({
		id: "hubCommands.cancelWithdraw",
		group: "extensions",
		label: "actions.hubCommands.cancelWithdraw",
		where: "global",
		command: ({ data }) =>
			data.scope ? ChangeWithdrawalCommand({ scope: data.scope, withdrawal: null }) : null,
	}),
	defineAction({
		id: "hubCommands.withdraw",
		group: "extensions",
		label: "actions.hubCommands.withdraw",
		where: "global",
		command: ({ data }) =>
			data.extensionId && data.confirmed === "true"
				? WithdrawExtensionCommand({ extensionId: data.extensionId })
				: null,
	}),
];
