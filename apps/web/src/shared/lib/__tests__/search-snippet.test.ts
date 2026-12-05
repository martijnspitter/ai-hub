import { describe, expect, it } from "vitest";
import { parseSnippet, snippetText } from "../search-snippet";

describe("parseSnippet", () => {
	it("splits the matches from the text around them", () => {
		expect(parseSnippet("We decided the <mark>migration</mark> goes out on Friday")).toEqual([
			{ text: "We decided the ", mark: false },
			{ text: "migration", mark: true },
			{ text: " goes out on Friday", mark: false },
		]);
	});

	it("handles a match at either end and several matches", () => {
		expect(parseSnippet("<mark>a</mark> b <mark>c</mark>")).toEqual([
			{ text: "a", mark: true },
			{ text: " b ", mark: false },
			{ text: "c", mark: true },
		]);
	});

	it("keeps any other markup as literal text, never as markup", () => {
		expect(parseSnippet("<img src=x onerror=alert(1)> <b>hi</b> <mark>x</mark>")).toEqual([
			{ text: "<img src=x onerror=alert(1)> <b>hi</b> ", mark: false },
			{ text: "x", mark: true },
		]);
	});

	it("ends an unclosed mark with the snippet and has no segments for nothing", () => {
		expect(parseSnippet("a <mark>b")).toEqual([
			{ text: "a ", mark: false },
			{ text: "b", mark: true },
		]);
		expect(parseSnippet("")).toEqual([]);
	});
});

describe("snippetText", () => {
	it("drops the marks only", () => {
		expect(snippetText("…the <mark>x</mark> <b>y</b>")).toBe("…the x <b>y</b>");
	});
});
