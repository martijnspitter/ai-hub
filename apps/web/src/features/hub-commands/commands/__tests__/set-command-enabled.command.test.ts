import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IHubCommandsAdapter } from "../../adapters/hub-commands.adapter";
import {
	createSetCommandEnabledHandler,
	SetCommandEnabledCommand,
} from "../set-command-enabled.command";

const unused = () => Promise.reject(new Error("unused"));

describe("SetCommandEnabledCommand handler", () => {
	it("is the remote set_command_enabled command", () => {
		expect(
			SetCommandEnabledCommand({ extensionId: "hub", commandId: "standup", enabled: false }),
		).toMatchObject({ type: "set_command_enabled", kind: "remote" });
	});

	it("flips the switch with an idempotency key and dispatches nothing: command.turned_* arrives on the stream", async () => {
		const asked: string[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: IHubCommandsAdapter = {
			listHubExtensions: unused,
			listPeople: unused,
			withdrawExtension: unused,
			setCommandEnabled: async (extensionId, commandId, enabled, key) => {
				asked.push(`${extensionId}/${commandId}:${enabled}:${key}`);
			},
		};
		await createSetCommandEnabledHandler(adapter)(
			withIdempotencyKey(
				SetCommandEnabledCommand({ extensionId: "hub", commandId: "standup", enabled: false }),
				"k1",
			),
			{ dispatch: (a) => dispatched.push(a) },
		);
		expect(asked).toEqual(["hub/standup:false:k1"]);
		expect(dispatched).toEqual([]);
	});
});
