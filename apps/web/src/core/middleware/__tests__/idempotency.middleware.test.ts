import { describe, expect, it } from "vitest";
import { type AnyCommand, defineCommand } from "@/core/commands/command";
import { CommandBus } from "@/core/commands/command-bus";
import { createIdempotencyMiddleware } from "../idempotency.middleware";

const PostThing = defineCommand<void, string | undefined>("post_thing", "remote");
const ToggleThing = defineCommand<void, string | undefined>("toggle_thing", "local");

describe("idempotency middleware", () => {
	it("stamps a key on remote commands only, without mutating the command", async () => {
		const seen: AnyCommand[] = [];
		const bus = new CommandBus(() => {}, [createIdempotencyMiddleware(() => "key-1")])
			.register(PostThing, (command) => {
				seen.push(command);
				return command.meta.idempotencyKey;
			})
			.register(ToggleThing, (command) => command.meta.idempotencyKey);
		const command = PostThing();

		await expect(bus.execute(command)).resolves.toEqual({ ok: true, value: "key-1" });
		await expect(bus.execute(ToggleThing())).resolves.toEqual({ ok: true, value: undefined });
		expect(command.meta.idempotencyKey).toBeUndefined();
		expect(Object.isFrozen(seen[0])).toBe(true);
	});

	it("keeps an existing key so retries reuse it", async () => {
		const bus = new CommandBus(() => {}, [createIdempotencyMiddleware(() => "new")]).register(
			PostThing,
			(command) => command.meta.idempotencyKey,
		);
		const retry = { ...PostThing(), meta: { idempotencyKey: "first" } };

		await expect(bus.execute(retry)).resolves.toEqual({ ok: true, value: "first" });
	});
});
