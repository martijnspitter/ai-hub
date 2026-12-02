import { describe, expect, it } from "vitest";
import { defineCommand } from "@/core/commands/command";
import { CommandBus } from "@/core/commands/command-bus";
import { type CommandLogEntry, createCommandLogMiddleware } from "../command-log.middleware";

const ToggleThing = defineCommand<void, string>("toggle_thing", "local");

describe("command log middleware", () => {
	it("logs type, kind, outcome and duration", async () => {
		const entries: CommandLogEntry[] = [];
		let clock = 0;
		const bus = new CommandBus(() => {}, [
			createCommandLogMiddleware(
				(entry) => entries.push(entry),
				() => (clock += 5),
			),
		]).register(ToggleThing, () => "done");

		await bus.execute(ToggleThing());

		expect(entries).toEqual([
			{ type: "toggle_thing", kind: "local", outcome: "ok", durationMs: 5 },
		]);
	});
});
