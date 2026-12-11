import { describe, expect, it } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import type { KnownSpaces } from "../local-stars-move.mapper";
import { StarsService } from "../stars.service";

const known: KnownSpaces = {
	channels: [{ id: "spc_dev", name: "dev" }],
	conversationIds: ["spc_dm_1"],
	starred: [],
};

function bus(local: readonly string[]) {
	const executed: AnyCommand[] = [];
	const fake: ICommandBus = {
		execute: (async (command: AnyCommand) => {
			executed.push(command);
			return {
				ok: true,
				value: command.type === "take_local_stars" ? local : undefined,
			} as CommandResult<unknown>;
		}) as ICommandBus["execute"],
	};
	return { fake, executed };
}

describe("StarsService.loadLocalStars", () => {
	it("takes the local stars, then sends one command per star the hub lacks", async () => {
		const { fake, executed } = bus(["spc_dev", "spc_dm_1", "spc_dm_9"]);
		await new StarsService(fake).loadLocalStars(known);

		expect(executed.map((c) => [c.type, c.payload])).toEqual([
			["take_local_stars", undefined],
			["set_channel_star", { spaceId: "spc_dev", starred: true }],
			["set_direct_conversation_star", { spaceId: "spc_dm_1", starred: true }],
		]);
	});

	it("sends nothing for a star the hub has, or when the browser had none", async () => {
		const withStar = bus(["spc_dev"]);
		await new StarsService(withStar.fake).loadLocalStars({ ...known, starred: ["spc_dev"] });
		const none = bus([]);
		await new StarsService(none.fake).loadLocalStars(known);

		expect(withStar.executed.map((c) => c.type)).toEqual(["take_local_stars"]);
		expect(none.executed.map((c) => c.type)).toEqual(["take_local_stars"]);
	});
});
