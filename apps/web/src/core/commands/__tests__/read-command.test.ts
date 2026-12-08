import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem, HubUnreachable } from "@/core/adapters/hub-api.adapter";
import type { HandlerContext } from "../command";
import { defineReadCommand } from "../read-command";

interface ThingsAdapter {
	list(filter: string): Promise<string[]>;
}
const loaded = (things: string[], filter: string): UnknownAction => ({
	type: "things/loaded",
	payload: { things, filter },
});

const adapter = (list: ThingsAdapter["list"]): ThingsAdapter => ({ list });

/** Runs the handler the way the bus does: its context records the dispatches. */
function dispatches(): { dispatched: UnknownAction[]; context: HandlerContext } {
	const dispatched: UnknownAction[] = [];
	return { dispatched, context: { dispatch: (action) => dispatched.push(action) } };
}

const ListThingsCommand = defineReadCommand({
	type: "list_things",
	read: (a: ThingsAdapter, filter: string) => a.list(filter),
	store: loaded,
	returns: true,
});

const SeedThingsCommand = defineReadCommand({
	type: "seed_things",
	read: (a: ThingsAdapter, filter: string) => a.list(filter),
	store: loaded,
});

describe("defineReadCommand", () => {
	it("defines the remote command of the given type, and its payload is the command's", () => {
		expect(ListThingsCommand("a")).toMatchObject({
			type: "list_things",
			kind: "remote",
			payload: "a",
		});
		expect(ListThingsCommand.type).toBe("list_things");
		expect(ListThingsCommand.kind).toBe("remote");
	});

	it("reads with the payload, dispatches what store made of the result exactly once, and returns the data with `returns`", async () => {
		const asked: string[] = [];
		const { dispatched, context } = dispatches();
		const things = adapter(async (filter) => {
			asked.push(filter);
			return ["x", "y"];
		});

		await expect(
			ListThingsCommand.handler(things)(ListThingsCommand("a"), context),
		).resolves.toEqual(["x", "y"]);
		expect(asked).toEqual(["a"]);
		expect(dispatched).toEqual([loaded(["x", "y"], "a")]);
	});

	it("resolves to nothing without `returns`, still dispatching once", async () => {
		const { dispatched, context } = dispatches();
		const things = adapter(async () => ["x"]);

		await expect(
			SeedThingsCommand.handler(things)(SeedThingsCommand("b"), context),
		).resolves.toBeUndefined();
		expect(dispatched).toEqual([loaded(["x"], "b")]);
	});

	it("dispatches nothing when the hub answers with a problem or can't be reached", async () => {
		for (const failure of [
			new HubApiProblem({
				type: "about:blank",
				title: "Internal Server Error",
				status: 500,
				code: "internal",
			}),
			new HubUnreachable(new TypeError("Failed to fetch")),
		]) {
			const { dispatched, context } = dispatches();
			const things = adapter(() => Promise.reject(failure));

			await expect(ListThingsCommand.handler(things)(ListThingsCommand("a"), context)).rejects.toBe(
				failure,
			);
			expect(dispatched).toHaveLength(0);
		}
	});
});
