import { describe, expect, it } from "vitest";
import type { WorkSwarm } from "../../types/work.types";
import { swarmNavViewModel } from "../work.mapper";

const swarm = (n: number): WorkSwarm => ({
	id: `swm_${n}`,
	title: `Swarm ${n}`,
	createdAt: "2026-12-04T10:00:00Z",
	subAgents: [],
});

describe("swarmNavViewModel", () => {
	it("lists up to three swarms and says how many more", () => {
		const nav = swarmNavViewModel([1, 2, 3, 4, 5].map(swarm));
		expect(nav.shown.map((s) => s.id)).toEqual(["swm_1", "swm_2", "swm_3"]);
		expect(nav.more).toBe(2);
		expect(nav.total).toBe(5);
	});
	it("has no more when three or fewer", () => {
		expect(swarmNavViewModel([swarm(1)])).toEqual({
			shown: [{ id: "swm_1", title: "Swarm 1" }],
			more: 0,
			total: 1,
		});
	});
});
