import { describe, expect, it } from "vitest";
import { defineAction } from "@/core/actions/action";
import { ActionRegistry } from "@/core/actions/action-registry";
import { type AnyCommand, defineCommand } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { PublishActionContextCommand } from "@/core/commands/publish-action-context.command";
import { ActionService } from "../action.service";

const Ping = defineCommand<{ to: string }, void>("ping", "local");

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

describe("ActionService", () => {
	const action = defineAction({
		group: "app",
		id: "ping.send",
		label: "nav.work",
		where: "global",
		command: (context) => (context.data.to ? Ping({ to: context.data.to }) : null),
	});

	const registry = new ActionRegistry().register(action);

	it("runs an action by executing its one command on the bus", async () => {
		const { bus, executed } = recordingBus();

		const result = await new ActionService(bus, registry).run(action, {
			contexts: [],
			data: { to: "x" },
		});

		expect(result?.ok).toBe(true);
		expect(executed).toEqual([Ping({ to: "x" })]);
	});

	it("runs nothing when the context can't create the command", async () => {
		const { bus, executed } = recordingBus();

		expect(
			await new ActionService(bus, registry).run(action, { contexts: [], data: {} }),
		).toBeNull();
		expect(executed).toEqual([]);
	});

	it("runs a registered action by its id, and nothing for an unknown one", async () => {
		const { bus, executed } = recordingBus();
		const service = new ActionService(bus, registry);

		await service.runById("ping.send", { contexts: [], data: { to: "y" } });
		expect(await service.runById("nope", { contexts: [], data: {} })).toBeNull();

		expect(executed).toEqual([Ping({ to: "y" })]);
	});

	it("publishes a view's context as a command", async () => {
		const { bus, executed } = recordingBus();

		await new ActionService(bus, registry).publish("s1", ["ask"], { askId: "ask_1" });

		expect(executed).toEqual([
			PublishActionContextCommand({ scope: "s1", contexts: ["ask"], data: { askId: "ask_1" } }),
		]);
	});
});
