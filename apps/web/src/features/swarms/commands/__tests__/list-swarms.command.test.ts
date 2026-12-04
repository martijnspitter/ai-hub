import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { ISwarmsAdapter } from "../../adapters/swarms.adapter";
import { swarmListLoaded } from "../../store/swarms.slice";
import type { SwarmList } from "../../types/swarms.types";
import { createListSwarmsHandler, ListSwarmsCommand } from "../list-swarms.command";

describe("ListSwarmsCommand handler", () => {
	it("reads the list and dispatches it exactly once", async () => {
		const list: SwarmList = {
			live: [{ id: "swm_1", title: "Fix it", working: true, subAgents: [] }],
			archived: [],
		};
		const dispatched: UnknownAction[] = [];
		const adapter = { listSwarms: async () => list } as unknown as ISwarmsAdapter;

		const result = await createListSwarmsHandler(adapter)(ListSwarmsCommand(), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(result).toBe(list);
		expect(dispatched).toEqual([swarmListLoaded(list)]);
	});
});
