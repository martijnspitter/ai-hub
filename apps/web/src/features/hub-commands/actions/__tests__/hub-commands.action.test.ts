import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { ChangeWithdrawalCommand } from "../../commands/change-withdrawal.command";
import { SetCommandEnabledCommand } from "../../commands/set-command-enabled.command";
import { WithdrawExtensionCommand } from "../../commands/withdraw-extension.command";
import { hubCommandsActions } from "../hub-commands.action";

const byId = (id: string) => hubCommandsActions.find((action) => action.id === id);

describe("hub commands actions (#738)", () => {
	it("turns a command off and on again", () => {
		const setEnabled = byId("hubCommands.setEnabled");
		expect(
			setEnabled?.command(
				contextOf({ extensionId: "hub", commandId: "standup", enabled: "false" }),
			),
		).toEqual(
			SetCommandEnabledCommand({ extensionId: "hub", commandId: "standup", enabled: false }),
		);
		expect(
			setEnabled?.command(contextOf({ extensionId: "hub", commandId: "standup", enabled: "true" })),
		).toEqual(
			SetCommandEnabledCommand({ extensionId: "hub", commandId: "standup", enabled: true }),
		);
		expect(setEnabled?.command(contextOf({ extensionId: "hub", commandId: "standup" }))).toBeNull();
		expect(setEnabled?.command(emptyActionContext)).toBeNull();
	});

	it("asks before it withdraws, and withdraws only once confirmed", () => {
		expect(
			byId("hubCommands.askWithdraw")?.command(
				contextOf({ scope: "s1", extensionId: "acme-oncall", name: "On-call" }),
			),
		).toEqual(
			ChangeWithdrawalCommand({
				scope: "s1",
				withdrawal: { extensionId: "acme-oncall", name: "On-call" },
			}),
		);
		expect(byId("hubCommands.cancelWithdraw")?.command(contextOf({ scope: "s1" }))).toEqual(
			ChangeWithdrawalCommand({ scope: "s1", withdrawal: null }),
		);
		expect(
			byId("hubCommands.withdraw")?.command(
				contextOf({ extensionId: "acme-oncall", confirmed: "true" }),
			),
		).toEqual(WithdrawExtensionCommand({ extensionId: "acme-oncall" }));
		expect(
			byId("hubCommands.withdraw")?.command(contextOf({ extensionId: "acme-oncall" })),
		).toBeNull();
	});

	it("have no key: they are a switch and a button on the page", () => {
		for (const action of hubCommandsActions) {
			expect(action.keybinding).toBeUndefined();
		}
	});
});
