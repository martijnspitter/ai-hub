import { describe, expect, it } from "vitest";
import { initialDiffView } from "../../types/diff.types";
import { binary, file, lockfile, record } from "../../types/diff-samples";
import type { DiffLinkContext } from "../diff-links.mapper";
import { adjacentFile, adjacentHunk, toDiffActionData } from "../diff-navigation.mapper";
import { partitionFiles, toDiffViewModel } from "../diff-view.mapper";

const links: DiffLinkContext = {
	surface: "page",
	threadId: "thr_1",
	threadPath: "",
	diffId: "art_2",
	mode: undefined,
};
const twoHunks = file("src/b.ts", {
	hunks: [...file("x").hunks, ...file("x").hunks],
});
const rec = record([file("src/a.ts"), twoHunks, file("src/c.ts", { hunks: [] }), lockfile, binary]);
const partition = partitionFiles(rec.document, initialDiffView);

describe("adjacentFile", () => {
	it("walks the tree's order: the stream, then the collapsed files", () => {
		expect(adjacentFile(partition, "src/c.ts", 1)).toBe("assets/logo.png");
		expect(adjacentFile(partition, "assets/logo.png", 1)).toBe("pnpm-lock.yaml");
		expect(adjacentFile(partition, "src/a.ts", -1)).toBeNull();
		expect(adjacentFile(partition, "pnpm-lock.yaml", 1)).toBeNull();
	});
});

describe("adjacentHunk", () => {
	it("starts at the first hunk of the file the view is on", () => {
		expect(adjacentHunk(partition, [], "src/b.ts", {}, 1)).toEqual({
			path: "src/b.ts",
			index: 0,
			file: 1,
		});
	});

	it("goes on from the hunk in the URL, across files, and stops at the ends", () => {
		expect(adjacentHunk(partition, [], "src/a.ts", { file: "src/a.ts", hunk: 0 }, 1)).toMatchObject(
			{
				path: "src/b.ts",
				index: 0,
			},
		);
		expect(adjacentHunk(partition, [], "src/b.ts", { file: "src/b.ts", hunk: 1 }, 1)).toBeNull();
		expect(
			adjacentHunk(partition, [], "src/b.ts", { file: "src/b.ts", hunk: 0 }, -1),
		).toMatchObject({
			path: "src/a.ts",
		});
	});

	it("skips a viewed file, which is folded", () => {
		expect(adjacentHunk(partition, ["src/a.ts"], "src/a.ts", {}, 1)).toMatchObject({
			path: "src/b.ts",
		});
	});

	it("goes back to the last hunk before the file the view is on", () => {
		expect(adjacentHunk(partition, [], "src/b.ts", {}, -1)).toMatchObject({
			path: "src/a.ts",
			index: 0,
		});
	});
});

describe("toDiffActionData", () => {
	const data = (current: string, search = {}, view = initialDiffView) => {
		const viewModel = toDiffViewModel({
			record: rec,
			failed: false,
			view,
			links,
			search: { file: current, ...search },
			preferredMode: "unified",
			narrow: false,
		});
		return toDiffActionData({
			diffId: "art_2",
			viewModel,
			partition: partitionFiles(rec.document, view),
			viewed: view.viewed,
			links,
			search: { file: current, ...search },
		});
	};

	it("offers the links its keys lead to and leaves out what isn't there", () => {
		const middle = data("src/b.ts");
		expect(middle).toMatchObject({
			diffId: "art_2",
			nextFileHref: "/threads/thr_1/diff/art_2?file=src%2Fc.ts",
			previousFileHref: "/threads/thr_1/diff/art_2?file=src%2Fa.ts",
			viewedPath: "src/b.ts",
			canSplit: "true",
		});
		expect(data("src/a.ts").previousFileHref).toBeUndefined();
	});

	it("offers show anyway only on a collapsed file that has content", () => {
		expect(data("src/a.ts").showPath).toBeUndefined();
		expect(data("pnpm-lock.yaml").showPath).toBe("pnpm-lock.yaml");
		expect(data("assets/logo.png").showPath).toBeUndefined();
	});

	it("offers the mode link only while ?mode= decides the mode", () => {
		expect(data("src/a.ts").modeHref).toBeUndefined();
		expect(data("src/a.ts", { mode: "split" }).modeHref).toBe(
			"/threads/thr_1/diff/art_2?file=src%2Fa.ts&mode=unified",
		);
	});
});
