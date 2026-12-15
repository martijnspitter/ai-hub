import { describe, expect, it } from "vitest";
import { scheduledSpecimens } from "../scheduled-samples.mapper";

describe("scheduledSpecimens", () => {
	const specimens = scheduledSpecimens();

	it("draws the picker in each of its states at a fixed moment", () => {
		const byKey = Object.fromEntries(specimens.pickers.map((s) => [s.key, s.picker]));
		expect(Object.keys(byKey)).toEqual(["empty", "quick", "custom", "error", "edit"]);
		expect(byKey.empty?.preview).toBe("");
		expect(byKey.quick?.preview).toBe("Goes out Tomorrow at 09:00.");
		expect(byKey.custom?.preview).toBe("Goes out Fri, Dec 18 at 14:30.");
		expect(byKey.error?.error).toBe("Pick a time at least 1 minute from now.");
		expect(byKey.edit).toMatchObject({ showBody: true, customSelected: true });
	});

	it("draws the list in each of its states, soonest first", () => {
		const byKey = Object.fromEntries(specimens.lists.map((s) => [s.key, s.list]));
		expect(Object.keys(byKey)).toEqual(["ready", "empty", "loading", "failed"]);
		expect(byKey.ready?.rows.map((row) => row.when)).toEqual([
			"Tue, Dec 15 at 09:00",
			"Today at 15:02",
			"Tomorrow at 09:00",
			"Mon, Dec 21 at 09:00",
		]);
		expect(byKey.ready?.rows.map((row) => row.state)).toEqual([
			"failed",
			"pending",
			"pending",
			"pending",
		]);
		expect(byKey.ready?.rows[0]?.failure).toBe(
			"The hub was down at its time and it was more than a day late, so it wasn't sent.",
		);
		expect(byKey.ready?.selectedId).toBe("sch_1");
		expect(byKey.empty?.rows).toEqual([]);
	});
});
