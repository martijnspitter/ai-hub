import { describe, expect, it } from "vitest";
import {
	applyFormat,
	caretText,
	continueBlock,
	type FormatKind,
	inOpenFence,
	replaceBeforeCaret,
	type TextState,
} from "../format";

/** `|` is the caret, `[` and `]` the selection, to read the cases: `"a [b] c"`. */
function parse(marked: string): TextState {
	const caret = marked.indexOf("|");
	if (caret !== -1) {
		return { value: marked.replace("|", ""), start: caret, end: caret };
	}
	const start = marked.indexOf("[");
	const end = marked.indexOf("]") - 1;
	return { value: marked.replace("[", "").replace("]", ""), start, end };
}
function show({ value, start, end }: TextState): string {
	return start === end
		? `${value.slice(0, start)}|${value.slice(start)}`
		: `${value.slice(0, start)}[${value.slice(start, end)}]${value.slice(end)}`;
}
const run = (kind: FormatKind, marked: string) => show(applyFormat(kind, parse(marked)));

describe("applyFormat", () => {
	const cases: [FormatKind, string, string][] = [
		["bold", "a [b] c", "a **[b]** c"],
		["bold", "a **[b]** c", "a [b] c"],
		["bold", "a [**b**] c", "a [b] c"],
		["bold", "a | c", "a **|** c"],
		["italic", "a [b] c", "a *[b]* c"],
		["code", "a [b_c] d", "a `[b_c]` d"],
		["strike", "a [b] c", "a ~~[b]~~ c"],
		["strike", "~~[b]~~", "[b]"],
		["link", "see [docs] now", "see [docs](|) now"],
		["link", "see | now", "see [|]() now"],
		["link", "see [https://x.y/a] now", "see [|](https://x.y/a) now"],
		["bulletList", "one|", "- one|"],
		["bulletList", "[one\ntwo]", "[- one\n- two]"],
		["bulletList", "[- one\n- two]", "[one\ntwo]"],
		["orderedList", "[one\ntwo]", "[1. one\n2. two]"],
		["orderedList", "[- one\n- two]", "[1. one\n2. two]"],
		["bulletList", "[1. one\n2. two]", "[- one\n- two]"],
		["quote", "[one\ntwo]", "[> one\n> two]"],
		["quote", "[> one]", "[one]"],
		["bulletList", "[one\n\ntwo]", "[- one\n\n- two]"],
		["codeBlock", "|", "```\n|\n```"],
		["codeBlock", "text|", "text\n```\n|\n```"],
		["codeBlock", "[a\nb]", "```\n[a\nb]\n```"],
	];
	for (const [kind, from, to] of cases) {
		it(`${kind}: ${JSON.stringify(from)} gives ${JSON.stringify(to)}`, () => {
			expect(run(kind, from)).toBe(to);
		});
	}
});

describe("inOpenFence", () => {
	const cases: [string, boolean][] = [
		["text|", false],
		["```|", true],
		["```js\nlet a|", true],
		["```js\nlet a\n```\nafter|", false],
		["~~~\nx|", true],
		["```\nx\n~~~\ny|", true],
		["````\n```\nx|", true],
		["```\n    ```\nx|", true],
		["  ```\nx|", true],
	];
	for (const [marked, expected] of cases) {
		it(`${JSON.stringify(marked)} is ${expected ? "" : "not "}in an open fence`, () => {
			const { value, start } = parse(marked);
			expect(inOpenFence(value, start)).toBe(expected);
		});
	}
});

describe("continueBlock (⇧↵)", () => {
	const cases: [string, string][] = [
		["a paragraph|", "a paragraph\n|"],
		["- item|", "- item\n- |"],
		["- |", "|"],
		["1. one|", "1. one\n2. |"],
		["9) nine|", "9) nine\n10) |"],
		["- [ ] task|", "- [ ] task\n- [ ] |"],
		["  - nested|", "  - nested\n  - |"],
		["> quoted|", "> quoted\n> |"],
		["> |", "|"],
		["```js\nlet a|", "```js\nlet a\n```\n|"],
	];
	for (const [from, to] of cases) {
		it(`${JSON.stringify(from)} continues as ${JSON.stringify(to)}`, () => {
			expect(show(continueBlock(parse(from)))).toBe(to);
		});
	}
});

describe("caretText and replaceBeforeCaret", () => {
	it("reads the line up to the caret, and whether it is the first", () => {
		expect(caretText("/gate x", 7)).toEqual({ text: "/gate x", atStart: true });
		expect(caretText("one\nhi @an", 10)).toEqual({ text: "hi @an", atStart: false });
	});
	it("completes a mention", () => {
		expect(show(replaceBeforeCaret(parse("hi @an| there"), 3, "@anna "))).toBe("hi @anna | there");
	});
});
