import { describe, expect, it } from "vitest";
import { type AnyCommand, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { GetServerInfoCommand } from "../../commands/get-server-info.command";
import { ServerInfoService } from "../server-info.service";

describe("ServerInfoService", () => {
	it("executes GetServerInfoCommand on the bus", async () => {
		const executed: AnyCommand[] = [];
		const bus: ICommandBus = {
			execute: async (command) => {
				executed.push(command);
				return { ok: false, failure: { code: "hub_unreachable", title: "offline" } };
			},
		};

		const result = await new ServerInfoService(bus).load();

		expect(executed).toEqual([GetServerInfoCommand()]);
		expect(result.ok).toBe(false);
	});

	it("loads quietly with the same command, quietly", async () => {
		const executed: AnyCommand[] = [];
		const bus: ICommandBus = {
			execute: async (command) => {
				executed.push(command);
				return { ok: false, failure: { code: "hub_unreachable", title: "offline" } };
			},
		};

		await new ServerInfoService(bus).loadQuietly();

		expect(executed).toEqual([withQuietFailure(GetServerInfoCommand())]);
		expect(executed[0]?.meta.quietFailure).toBe(true);
	});
});
