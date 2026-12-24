import { describe, expect, it } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { SpacesService } from "../spaces.service";

function bus(answers: Record<string, CommandResult<unknown>>) {
	const executed: AnyCommand[] = [];
	const fake: ICommandBus = {
		execute: async (command) => {
			executed.push(command);
			return (answers[command.type] ?? { ok: true, value: undefined }) as never;
		},
	};
	return { fake, executed };
}

describe("SpacesService.loadSpace", () => {
	it("loads a channel by name, else a direct conversation by id, else nothing", async () => {
		const { fake, executed } = bus({});
		const service = new SpacesService(fake);

		await service.loadSpace("dev", null);
		await service.loadSpace(null, "spc_dm");
		await expect(service.loadSpace(null, null)).resolves.toEqual({ ok: true, value: undefined });

		expect(executed.map(({ type, payload }) => ({ type, payload }))).toEqual([
			{ type: "list_threads", payload: { channel: "dev" } },
			{ type: "list_direct_conversation_threads", payload: { conversationId: "spc_dm" } },
		]);
	});
});
