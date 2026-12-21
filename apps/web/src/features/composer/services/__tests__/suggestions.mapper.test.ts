import { describe, expect, it } from "vitest";
import { suggest } from "../suggestions.mapper";

const people = [
	{ id: "usr_anna", handle: "anna", displayName: "Anna" },
	{ id: "usr_bob", handle: "bob", displayName: "Bob Annandale" },
];

describe("suggest", () => {
	it("lists people and their agents by handle first, then by name", () => {
		expect(suggest(people, "an").map((s) => s.handle)).toEqual([
			"anna",
			"anna/agent",
			"bob",
			"bob/agent",
		]);
		expect(suggest(people, "bob/").map((s) => s.handle)).toEqual(["bob/agent"]);
		expect(suggest(people, "")).toHaveLength(4);
		expect(suggest(people, "anna/agent")[0]?.label).toBe("Anna's agent");
	});

	const agents = [
		{
			id: "agt_anna",
			handle: "anna/agent",
			mentionName: "alfred",
			name: "Alfred",
			named: true,
			ownerHandle: "anna",
			ownerName: "Anna",
		},
	];

	it("suggests a named agent by its mention name, with its owner", () => {
		expect(suggest(people, "alf", agents)).toEqual([
			{ handle: "alfred", label: "Alfred · Anna's agent" },
		]);
		expect(suggest(people, "ann", agents).map((s) => s.handle)).toEqual([
			"anna",
			"anna/agent",
			"bob",
			"bob/agent",
		]);
		expect(suggest(people, "anna/", agents)[0]?.label).toBe("Alfred · Anna's agent");
	});
});
