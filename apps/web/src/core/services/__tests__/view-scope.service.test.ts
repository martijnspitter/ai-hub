import { describe, expect, it } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { EndViewScopeCommand } from "@/core/commands/end-view-scope.command";
import { SettleRequestCommand } from "@/core/commands/settle-request.command";
import { StartRequestCommand } from "@/core/commands/start-request.command";
import { ViewScopeService } from "../view-scope.service";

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

describe("ViewScopeService", () => {
	it("starts a request, runs it, then settles that run with its outcome", async () => {
		const { bus, executed } = recordingBus();
		const failure = { code: "hub_unreachable", title: "Unreachable" };
		const request = async (): Promise<CommandResult<string>> => ({ ok: false, failure });

		const result = await new ViewScopeService(bus, () => "r1").track("s1", "space", request);

		expect(result).toEqual({ ok: false, failure });
		expect(executed).toEqual([
			StartRequestCommand({ scope: "s1", name: "space", run: "r1" }),
			SettleRequestCommand({ scope: "s1", name: "space", run: "r1", ok: false }),
		]);
	});

	it("ends a scope with EndViewScopeCommand", async () => {
		const { bus, executed } = recordingBus();

		await new ViewScopeService(bus).end("s1");

		expect(executed).toEqual([EndViewScopeCommand({ scope: "s1" })]);
	});
});
