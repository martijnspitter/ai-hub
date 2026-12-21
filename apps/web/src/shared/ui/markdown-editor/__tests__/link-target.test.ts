import { describe, expect, it } from "vitest";
import { linkTarget } from "../link-target";

describe("linkTarget", () => {
	const cases: [string, string | null][] = [
		["https://example.com/a_b?c=1", "https://example.com/a_b?c=1"],
		["  http://example.com  ", "http://example.com"],
		["example.com", "https://example.com"],
		["docs.example.com/guide#top", "https://docs.example.com/guide#top"],
		["example.com:8080/x", "https://example.com:8080/x"],
		["mailto:anna@example.org", "mailto:anna@example.org"],
		["anna@example.org", "mailto:anna@example.org"],
		["javascript:alert(1)", null],
		["data:text/html,<b>x</b>", null],
		["ftp://example.com", null],
		["not a link", null],
		["/relative/path", null],
		["#anchor", null],
		["", null],
		["   ", null],
		["localhost", null],
	];
	for (const [input, expected] of cases) {
		it(`${JSON.stringify(input)} is ${JSON.stringify(expected)}`, () => {
			expect(linkTarget(input)).toBe(expected);
		});
	}
});
