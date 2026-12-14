import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IHubCommandsAdapter } from "../../adapters/hub-commands.adapter";
import {
	createWithdrawExtensionHandler,
	WithdrawExtensionCommand,
} from "../withdraw-extension.command";

const unused = () => Promise.reject(new Error("unused"));

describe("WithdrawExtensionCommand handler", () => {
	it("is the remote withdraw_extension command", () => {
		expect(WithdrawExtensionCommand({ extensionId: "acme-oncall" })).toMatchObject({
			type: "withdraw_extension",
			kind: "remote",
		});
	});

	it("withdraws by id and dispatches nothing: extension.withdrawn arrives on the stream", async () => {
		const withdrawn: string[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: IHubCommandsAdapter = {
			listHubExtensions: unused,
			listPeople: unused,
			setCommandEnabled: unused,
			withdrawExtension: async (extensionId) => {
				withdrawn.push(extensionId);
			},
		};
		await createWithdrawExtensionHandler(adapter)(
			withIdempotencyKey(WithdrawExtensionCommand({ extensionId: "acme-oncall" }), "k1"),
			{ dispatch: (a) => dispatched.push(a) },
		);
		expect(withdrawn).toEqual(["acme-oncall"]);
		expect(dispatched).toEqual([]);
	});
});
