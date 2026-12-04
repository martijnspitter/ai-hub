import { describe, expect, it } from "vitest";
import { defineCommand } from "@/core/commands/command";
import { CommandBus } from "@/core/commands/command-bus";
import { createSettleMiddleware } from "../settle.middleware";

const Post = defineCommand<void, string>("post", "local");
const Other = defineCommand<void, void>("other", "local");

describe("settle middleware", () => {
	it("dispatches what the settler of the command's type says, from its result", async () => {
		const dispatched: unknown[] = [];
		const bus = new CommandBus(
			() => undefined,
			[
				createSettleMiddleware((action) => dispatched.push(action), {
					post: (_command, result) => ({ type: "settled", payload: result.ok }),
				}),
			],
		);
		bus.register(Post, () => "id").register(Other, () => undefined);

		await bus.execute(Post());
		await bus.execute(Other());

		expect(dispatched).toEqual([{ type: "settled", payload: true }]);
	});

	it("dispatches nothing when the settler has nothing to say", async () => {
		const dispatched: unknown[] = [];
		const bus = new CommandBus(
			() => undefined,
			[createSettleMiddleware((action) => dispatched.push(action), { post: () => null })],
		);
		bus.register(Post, () => "id");

		await bus.execute(Post());

		expect(dispatched).toEqual([]);
	});
});
