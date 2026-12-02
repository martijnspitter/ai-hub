import { describe, expect, it } from "vitest";
import type { AnyCommand } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { GetThreadCommand } from "../../commands/get-thread.command";
import { ListChannelsCommand } from "../../commands/list-channels.command";
import { ListThreadsCommand } from "../../commands/list-threads.command";
import { ChannelsService } from "../channels.service";

describe("ChannelsService", () => {
	it("executes one read command per load", async () => {
		const executed: AnyCommand[] = [];
		const bus: ICommandBus = {
			execute: async (command) => {
				executed.push(command);
				return { ok: true, value: undefined as never };
			},
		};
		const service = new ChannelsService(bus);

		await service.loadChannels();
		await service.loadThreads("dev");
		await service.loadThread("msg_1");

		expect(executed).toEqual([
			ListChannelsCommand(),
			ListThreadsCommand({ channel: "dev" }),
			GetThreadCommand({ threadId: "msg_1" }),
		]);
	});
});
