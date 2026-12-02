import { describe, expect, it } from "vitest";
import type { AnyCommand } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { ChangeAskConfirmationCommand } from "../../commands/change-ask-confirmation.command";
import { InboxService } from "../inbox.service";

function recordingBus() {
	const executed: AnyCommand[] = [];
	const bus: ICommandBus = {
		execute: async (command) => {
			executed.push(command);
			return { ok: true, value: undefined } as never;
		},
	};
	return { bus, executed };
}

describe("InboxService.changeConfirmation", () => {
	it("keeps or drops the answer waiting for confirmation with ChangeAskConfirmationCommand", async () => {
		const { bus, executed } = recordingBus();
		const confirmation = { itemId: "inb_1", askId: "ask_1", answer: "approve" };
		const service = new InboxService(bus);

		await service.changeConfirmation("s1", confirmation);
		await service.changeConfirmation("s1", null);

		expect(executed).toEqual([
			ChangeAskConfirmationCommand({ scope: "s1", confirmation }),
			ChangeAskConfirmationCommand({ scope: "s1", confirmation: null }),
		]);
	});
});
