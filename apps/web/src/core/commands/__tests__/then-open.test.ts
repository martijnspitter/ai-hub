import { describe, expect, it } from "vitest";
import { type CommandResult, defineCommand } from "../command";
import { CommandBus } from "../command-bus";
import { NavigateCommand } from "../navigate.command";
import { createThenOpenMiddleware, ThenOpenRegistry, thenOpenIf, withThenOpen } from "../then-open";

const MakeThing = defineCommand<{ readonly name: string; readonly fail?: boolean }, string>(
	"make_thing",
	"remote",
);

function setup() {
	const opened: { path: string; replace?: boolean | undefined }[] = [];
	const registry = new ThenOpenRegistry().register(
		MakeThing,
		(payload, id) => `/things/${payload.name}/${id}`,
	);
	// biome-ignore lint/style/useConst: the middleware needs the bus it is installed in
	let bus: CommandBus;
	const failing: CommandResult<unknown> = { ok: false, failure: { code: "x", title: "no" } };
	bus = new CommandBus(
		() => undefined,
		[
			async (command, next) =>
				command.type === "make_thing" && (command.payload as { fail?: boolean }).fail
					? failing
					: next(command),
			createThenOpenMiddleware(registry, (command) => bus.execute(command)),
		],
	);
	bus.register(MakeThing, (command) => `id-${command.payload.name}`);
	bus.register(NavigateCommand, (command) => {
		opened.push(command.payload);
	});
	return { bus, opened };
}

describe("then-open", () => {
	it("opens the result through a NavigateCommand once the command succeeded", async () => {
		const { bus, opened } = setup();
		const result = await bus.execute(withThenOpen(MakeThing({ name: "a" })));
		expect(result).toEqual({ ok: true, value: "id-a" });
		expect(opened).toEqual([{ path: "/things/a/id-a" }]);
	});

	it("opens nothing when the command failed, and returns its failure", async () => {
		const { bus, opened } = setup();
		const result = await bus.execute(withThenOpen(MakeThing({ name: "a", fail: true })));
		expect(result.ok).toBe(false);
		expect(opened).toEqual([]);
	});

	it("opens nothing unless the command asked to", async () => {
		const { bus, opened } = setup();
		await bus.execute(MakeThing({ name: "a" }));
		expect(opened).toEqual([]);
	});

	it("thenOpenIf asks only for the string 'true' (action context data)", () => {
		expect(thenOpenIf("true", MakeThing({ name: "a" })).meta.thenOpen).toBe(true);
		expect(thenOpenIf(undefined, MakeThing({ name: "a" })).meta.thenOpen).toBeUndefined();
	});

	it("refuses a second path for one command type", () => {
		expect(
			() =>
				setup() &&
				new ThenOpenRegistry().register(MakeThing, () => "/").register(MakeThing, () => "/"),
		).toThrow();
	});

	it("opens nothing when the command knows no place for what it made", async () => {
		const opened: unknown[] = [];
		const registry = new ThenOpenRegistry().register(MakeThing, () => null);
		const bus = new CommandBus(
			() => undefined,
			[createThenOpenMiddleware(registry, async (command) => void opened.push(command))],
		);
		bus.register(MakeThing, () => "id");

		const result = await bus.execute(withThenOpen(MakeThing({ name: "x" })));

		expect(result.ok).toBe(true);
		expect(opened).toEqual([]);
	});
});
