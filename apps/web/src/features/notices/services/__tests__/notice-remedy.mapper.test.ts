import { describe, expect, it } from "vitest";
import { remedyOf } from "../notice-remedy.mapper";

describe("remedyOf", () => {
	it("leads to Settings → Connections when GitHub isn't connected", () => {
		expect(remedyOf("github_not_connected")).toEqual({
			label: "Open connections",
			actionId: "settings.connections",
			data: {},
		});
	});

	it("offers nothing for another failure", () => {
		expect(remedyOf("github_unavailable")).toBeNull();
		expect(remedyOf("thread_not_found")).toBeNull();
	});
});
