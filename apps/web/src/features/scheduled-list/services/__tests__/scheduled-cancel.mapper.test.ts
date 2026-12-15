import { describe, expect, it } from "vitest";
import { toCancelDialog } from "../scheduled-cancel.mapper";

describe("toCancelDialog", () => {
	it("is closed while nothing is being cancelled", () => {
		expect(toCancelDialog(null)).toEqual({ open: false, title: "", description: "" });
	});

	it("names what would be erased, and says there is no undo", () => {
		const dialog = toCancelDialog({ id: "sch_1", where: "#dev", snippet: "Restart the swarm" });
		expect(dialog.open).toBe(true);
		expect(dialog.description).toContain("#dev");
		expect(dialog.description).toContain("Restart the swarm");
		expect(dialog.description).toContain("no undo");
	});
});
