import { describe, expect, it } from "vitest";
import type { MachineSource } from "../../types/machines.types";
import { checkViewModel, machineRowsViewModel } from "../machines.mapper";

const base: MachineSource = {
	id: "run_a",
	name: "a",
	presence: "idle",
	presenceChangedAt: "2026-12-01T10:00:00Z",
	harnesses: [],
	repos: [],
	isolation: { name: "none", version: "" },
	keepAwake: false,
	keepingAwake: false,
};

describe("machine rows", () => {
	it("lists working machines first, then idle, then offline, and shows their inventory", () => {
		const list = machineRowsViewModel([
			{ ...base, id: "a", name: "a", presence: "offline" },
			{ ...base, id: "b", name: "b", presence: "working", harnesses: ["pi", "claude-code"] },
			{ ...base, id: "c", name: "c", presence: "idle" },
		]);
		expect(list.map((r) => r.id)).toEqual(["b", "c", "a"]);
		expect(list[0]).toMatchObject({ presence: "working", tone: "accent" });
		expect(list[0]?.harnesses).toBe("pi, claude-code");
		expect(list[1]?.tone).toBe("success");
		expect(list[2]).toMatchObject({
			presence: "offline",
			tone: "neutral",
			harnesses: "none reported",
		});
		expect(list[2]?.isolation).toBe("no isolation");
		const nono = machineRowsViewModel([
			{ ...base, id: "d", name: "d", isolation: { name: "nono", version: "0.83.0" } },
		]);
		expect(nono[0]?.isolation).toBe("nono 0.83.0");
	});

	it("leaves the version and the checks out while the hub doesn't say them", () => {
		const [row] = machineRowsViewModel([base]);
		expect(row?.version).toBeNull();
		expect(row?.checks).toEqual([]);
	});

	it("words the hub's verdict: the version, and each check with its detail and, for a ✗, its fix", () => {
		const [row] = machineRowsViewModel([
			{
				...base,
				version: "0.3.5",
				checks: [
					{
						key: "versions",
						ok: false,
						detail: "hub 0.3.5 is older than this hub (0.4.0)",
						fix: "hub update",
					},
					{ key: "daemon", ok: true, detail: "running as a service", fix: "hub daemon start" },
				],
			},
		]);
		expect(row?.version).toBe("hub 0.3.5");
		expect(row?.checks.map((c) => [c.key, c.ok, c.detail, c.fix])).toEqual([
			["versions", false, "hub 0.3.5 is older than this hub (0.4.0)", "hub update"],
			["daemon", true, "running as a service", null],
		]);
		expect(row?.checks[0]?.label).toBe("hub and daemon versions match this hub");
		expect(row?.checks[0]?.srLabel).toBe("hub and daemon versions match this hub: failing");
		expect(row?.checks[1]?.srLabel).toBe("The daemon is running: passing");
	});

	it("shows a check it doesn't know as its key", () => {
		expect(checkViewModel({ key: "gpu", ok: false, detail: null, fix: "buy one" })).toMatchObject({
			label: "gpu",
			ok: false,
			fix: "buy one",
		});
	});
});
