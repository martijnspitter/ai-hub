import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { defineCommand } from "../command";
import { CommandBus, type Middleware } from "../command-bus";

const Echo = defineCommand<{ text: string }, string>("echo", "local");

describe("CommandBus", () => {
	it("runs the registered handler and wraps its value", async () => {
		const bus = new CommandBus(() => {}).register(Echo, (command) => command.payload.text);

		await expect(bus.execute(Echo({ text: "hi" }))).resolves.toEqual({ ok: true, value: "hi" });
	});

	it("runs middleware in order around the handler", async () => {
		const calls: string[] = [];
		const trace =
			(name: string): Middleware =>
			async (command, next) => {
				calls.push(`${name}:before`);
				const result = await next(command);
				calls.push(`${name}:after`);
				return result;
			};
		const bus = new CommandBus(() => {}, [trace("outer"), trace("inner")]).register(Echo, () => {
			calls.push("handler");
			return "ok";
		});

		await bus.execute(Echo({ text: "" }));

		expect(calls).toEqual([
			"outer:before",
			"inner:before",
			"handler",
			"inner:after",
			"outer:after",
		]);
	});

	it("passes dispatch to handlers and allows at most one dispatch", async () => {
		const dispatched: UnknownAction[] = [];
		const Twice = defineCommand<void, void>("twice", "local");
		const bus = new CommandBus((action) => dispatched.push(action))
			.register(Echo, (command, { dispatch }) => {
				dispatch({ type: "echoed" });
				return command.payload.text;
			})
			.register(Twice, (_command, { dispatch }) => {
				dispatch({ type: "first" });
				dispatch({ type: "second" });
			});

		await bus.execute(Echo({ text: "x" }));
		await expect(bus.execute(Twice())).rejects.toThrow("twice handler dispatched more than once");

		expect(dispatched.map((action) => action.type)).toEqual(["echoed", "first"]);
	});

	it("rejects unknown commands and duplicate handlers", async () => {
		const bus = new CommandBus(() => {}).register(Echo, () => "");

		expect(() => bus.register(Echo, () => "")).toThrow("already registered");
		await expect(bus.execute(defineCommand<void, void>("nope", "local")())).rejects.toThrow(
			"no handler registered for nope",
		);
	});
});
