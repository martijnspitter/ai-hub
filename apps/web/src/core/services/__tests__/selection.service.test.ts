import { describe, expect, it } from "vitest";
import { ChangeSelectionCommand } from "@/core/commands/change-selection.command";
import type { AnyCommand } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { SelectionService } from "../selection.service";

describe("SelectionService", () => {
	it("changes a list's selection with one ChangeSelectionCommand", async () => {
		const executed: AnyCommand[] = [];
		const bus: ICommandBus = {
			execute: async (command) => {
				executed.push(command);
				return { ok: true, value: undefined } as never;
			},
		};

		await new SelectionService(bus).changeSelection("s1", "set", ["a", "b"], "b");

		expect(executed).toEqual([
			ChangeSelectionCommand({ scope: "s1", move: "set", ids: ["a", "b"], id: "b" }),
		]);
	});
});
