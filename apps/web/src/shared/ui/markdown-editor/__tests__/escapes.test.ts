// The two properties behind decision 3, over generated text (a fixed seed, so a failure repeats): what the editor writes
// for plain text contains no backslash when the text has no Markdown special (rule 1), and for any text at all the
// renderer reads back exactly that text (rule 2: "fewer, never wrong").
import type { Nodes } from "mdast";
import { afterAll, beforeAll, describe, expect, it } from "vitest";
import { parseMarkdown } from "@/shared/lib/markdown-pipeline";
import { type Converter, createConverter } from "../corpus/convert";

let editor: Converter;
beforeAll(async () => {
	editor = await createConverter();
});
afterAll(async () => {
	await editor.destroy();
});

/** A small deterministic generator (mulberry32). */
function random(seed: number) {
	let state = seed;
	return () => {
		state = (state + 0x6d2b79f5) | 0;
		let t = Math.imul(state ^ (state >>> 15), 1 | state);
		t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}

const pick = <T>(next: () => number, items: readonly T[]): T =>
	items[Math.floor(next() * items.length)] as T;

const letters = [..."abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"];
const joiners = [..."_.:/@#-"];

/**
 * A word from the alphabet of rule 1: letters, digits and `_ . - / @ # :`, starting and ending with a letter or digit, no two
 * joiners side by side. (`u:_@G_:3` is emphasis to CommonMark, `_` after punctuation can open it, so writing it escaped is
 * right: the rule is about words, tokens and paths, where a joiner sits between letters and digits.)
 */
function word(next: () => number): string {
	const length = 1 + Math.floor(next() * 14);
	let out = "";
	for (let i = 0; i < length; i++) {
		const afterJoiner = joiners.includes(out.at(-1) ?? "");
		const edge = i === 0 || i === length - 1;
		out += edge || afterJoiner || next() < 0.7 ? pick(next, letters) : pick(next, joiners);
	}
	return out;
}

function textOf(node: Nodes): string {
	if (node.type === "text" || node.type === "inlineCode") return node.value;
	return "children" in node ? (node.children as Nodes[]).map(textOf).join("") : "";
}

describe("rule 1: never a backslash inside a word", () => {
	it("writes text from the alphabet of tokens and paths as it was, without a backslash", () => {
		const next = random(20261220);
		for (let n = 0; n < 400; n++) {
			const text = Array.from({ length: 1 + Math.floor(next() * 6) }, () => word(next)).join(" ");
			expect(editor.writeText(text), JSON.stringify(text)).toBe(text);
		}
	});
});

describe("rule 2: the renderer reads back what was typed", () => {
	const pieces = [
		"a",
		"b",
		"foo_bar",
		"_x",
		"x_",
		"_",
		"__",
		"*",
		"**",
		"***",
		"~",
		"~~",
		"`",
		"``",
		"[",
		"]",
		"(",
		")",
		"<",
		">",
		"&",
		"&amp;",
		"&#38;",
		"#",
		"##",
		"-",
		"+",
		"1.",
		"2)",
		"!",
		"\\",
		"|",
		":",
		"@",
		"=",
		"www.x.y",
		"https://x.y/a_b",
		"me@x.io",
		"[x]",
		"[a](b)",
		"![a](b)",
		"<T>",
		"</b>",
		"<b>",
		"*a*",
		"_a_",
		"`a`",
		"~~a~~",
		"x*y",
		"x_y",
		"\\*",
		"> ",
		"- ",
		"# ",
		"```",
		"---",
		"===",
		"[^1]",
		"[a]: b",
		"<https://x.y>",
	];
	it("holds for generated text with every special in it", () => {
		const next = random(812);
		const failures: string[] = [];
		for (let n = 0; n < 3000; n++) {
			const parts = Array.from({ length: 1 + Math.floor(next() * 6) }, () => pick(next, pieces));
			let text = "";
			for (const part of parts) {
				// A bare address runs on over a backslash: `https://x.y\<` is one link, escaped or not. A known limit of GFM's
				// autolinks, so an address in this test is always followed by a space.
				text += `${next() < 0.5 && !/:\/\/|www\.|@/.test(text.split(" ").at(-1) ?? "") ? part : ` ${part}`}`;
			}
			text = text.trim();
			if (text === "") continue;
			const written = editor.writeText(text);
			const tree = parseMarkdown(written);
			const [paragraph, ...rest] = tree.children;
			const read = paragraph?.type === "paragraph" && rest.length === 0 ? textOf(paragraph) : null;
			if (read !== text)
				failures.push(
					`${JSON.stringify(text)} -> ${JSON.stringify(written)} -> ${JSON.stringify(read)}`,
				);
		}
		expect(failures.slice(0, 25)).toEqual([]);
	});
});
