import { describe, expect, it } from "vitest";
import { parseSearchQuery, removeSearchChip } from "../search-query";

describe("parseSearchQuery", () => {
	it("finds every operator as a chip and keeps the rest as text", () => {
		const parsed = parseSearchQuery(
			"migration in:#dev from:@anna after:2026-12-01 before:2026-12-31 is:open has:card",
		);
		expect(parsed.text).toBe("migration");
		expect(parsed.chips.map((chip) => [chip.operator, chip.value])).toEqual([
			["in", "#dev"],
			["from", "@anna"],
			["after", "2026-12-01"],
			["before", "2026-12-31"],
			["is", "open"],
			["has", "card"],
		]);
	});

	it("keeps an agent author as written and repeated operators apart", () => {
		const parsed = parseSearchQuery("from:@anna/agent from:@bob");
		expect(parsed.chips.map((chip) => chip.value)).toEqual(["@anna/agent", "@bob"]);
		expect(parsed.text).toBe("");
	});

	it("never takes an operator out of a quoted phrase or an exclusion", () => {
		const parsed = parseSearchQuery('"say in:#dev" -"from:@x" -old a or b');
		expect(parsed.chips).toEqual([]);
		expect(parsed.text).toBe('"say in:#dev" -"from:@x" -old a or b');
	});

	it("ignores case in the operator, and an unknown or empty operator is a word", () => {
		const parsed = parseSearchQuery("IN:#dev foo:bar in: ENG-1234");
		expect(parsed.chips.map((chip) => chip.operator)).toEqual(["in"]);
		expect(parsed.text).toBe("foo:bar in: ENG-1234");
	});

	it("treats an unclosed quote as a phrase to the end", () => {
		expect(parseSearchQuery('"in:#dev open').chips).toEqual([]);
	});

	it("is empty for an empty query", () => {
		expect(parseSearchQuery("   ")).toEqual({ text: "", chips: [] });
	});
});

describe("removeSearchChip", () => {
	it("takes one chip out and tidies the spaces", () => {
		const query = "migration in:#dev  from:@anna";
		const chip = parseSearchQuery(query).chips[0];
		expect(chip && removeSearchChip(query, chip)).toBe("migration from:@anna");
	});

	it("takes out the right one of two equal chips", () => {
		const query = "in:#dev x in:#dev";
		const chip = parseSearchQuery(query).chips[1];
		expect(chip && removeSearchChip(query, chip)).toBe("in:#dev x");
	});
});
