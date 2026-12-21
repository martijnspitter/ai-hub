import type { Nodes, Root } from "mdast";
import { afterAll, beforeAll, describe, expect, it } from "vitest";
import { parseMarkdown } from "@/shared/lib/markdown-pipeline";
import { type Converter, createConverter } from "../corpus/convert";
import { corpus } from "../corpus/corpus.fixtures";

let editor: Converter;
beforeAll(async () => {
	editor = await createConverter();
});
afterAll(async () => {
	await editor.destroy();
});

type Plain = { type: string; value?: string; children?: Plain[]; [key: string]: unknown };

/** mdast as the parity test compares it: no positions, adjacent texts merged. */
function normalise(tree: Root | Nodes): Plain {
	const walk = (node: Nodes): Plain => {
		const { position: _position, ...rest } = node;
		const children = "children" in node ? (node.children as Nodes[]).map(walk) : undefined;
		const merged: Plain[] = [];
		for (const child of children ?? []) {
			const last = merged.at(-1);
			if (last?.type === "text" && child.type === "text")
				last.value = `${last.value}${child.value}`;
			else merged.push(child);
		}
		return { ...rest, ...(children ? { children: merged } : {}) } as Plain;
	};
	return walk(tree);
}

/**
 * What a reader sees as text: for a source with a node the editor has no node for (raw HTML, an image) the editor writes
 * it as text, so there the parity is the text itself, not the tree (the renderer drops raw HTML and draws an image).
 */
function textOf(node: Nodes, source: string): string {
	if (node.type === "image") {
		return source.slice(node.position?.start.offset, node.position?.end.offset);
	}
	if (node.type === "text" || node.type === "html") return node.value;
	return "children" in node
		? (node.children as Nodes[]).map((child) => textOf(child, source)).join("")
		: "";
}

describe("the corpus (ADR-0040 decision 3)", () => {
	for (const item of corpus) {
		describe(item.name, () => {
			it("G1: the renderer reads what the editor writes as it read the source", () => {
				const written = editor.roundTrip(item.markdown);
				if (item.becomesText) {
					expect(textOf(parseMarkdown(written), written)).toBe(
						textOf(parseMarkdown(item.markdown), item.markdown),
					);
					return;
				}
				expect(normalise(parseMarkdown(written))).toEqual(normalise(parseMarkdown(item.markdown)));
			});

			it("G2: writing what was written changes nothing", () => {
				const once = editor.roundTrip(item.markdown);
				expect(editor.roundTrip(once)).toBe(once);
			});

			if (item.writes !== undefined) {
				it("writes the documented normal form", () => {
					expect(editor.roundTrip(item.markdown)).toBe(item.writes);
				});
			}

			if (item.verbatim) {
				it("G3: writes the source byte for byte", () => {
					expect(editor.roundTrip(item.markdown)).toBe(item.markdown);
				});
			}

			if (item.noBackslash) {
				it("G4: writes no backslash", () => {
					expect(editor.roundTrip(item.markdown)).not.toContain("\\");
				});
			}
		});
	}
});
