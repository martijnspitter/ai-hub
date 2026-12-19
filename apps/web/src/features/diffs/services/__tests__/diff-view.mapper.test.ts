import { describe, expect, it } from "vitest";
import { initialDiffView } from "../../types/diff.types";
import { binary, file, lockfile, record } from "../../types/diff-samples";
import type { DiffLinkContext } from "../diff-links.mapper";
import { currentPath, effectiveMode, partitionFiles, toDiffViewModel } from "../diff-view.mapper";

const page: DiffLinkContext = {
	surface: "page",
	threadId: "thr_1",
	threadPath: "",
	diffId: "art_2",
	mode: undefined,
};
const panel: DiffLinkContext = {
	...page,
	surface: "panel",
	threadPath: "/channels/dev/threads/thr_1",
};

const input = (over: Partial<Parameters<typeof toDiffViewModel>[0]> = {}) => ({
	record: record([file("src/a.ts"), file("src/b.ts"), lockfile, binary], ["art_1", "art_2"]),
	failed: false,
	view: initialDiffView,
	links: page,
	search: {},
	preferredMode: "unified" as const,
	narrow: false,
	...over,
});

describe("toDiffViewModel", () => {
	it("is loading until the diff is read, and says in words why a read failed", () => {
		expect(toDiffViewModel(input({ record: undefined })).state).toBe("loading");
		const failed = toDiffViewModel(
			input({ record: undefined, failed: true, failureCode: "artifact_not_found" }),
		);
		expect(failed).toMatchObject({ state: "failed" });
		expect(failed.failure).toContain("isn't there");
	});

	it("draws the first file as current and puts collapsed files in the notes, not the stream", () => {
		const vm = toDiffViewModel(input());
		expect(vm.files.map((f) => f.path)).toEqual(["src/a.ts", "src/b.ts"]);
		expect(vm.collapsedFiles.map((f) => f.path)).toEqual(["assets/logo.png", "pnpm-lock.yaml"]);
		expect(vm.current).toBe("src/a.ts");
		expect(vm.treeTitle).toBe("Files · 2");
		expect(vm.collapsedTitle).toBe("Collapsed · 2");
		expect(vm.collapsedFiles.every((f) => f.hunks.length === 0 && f.note !== null)).toBe(true);
	});

	it("keeps the current file in ?file= and scrolls to it only when the URL names it", () => {
		const plain = toDiffViewModel(input());
		expect(plain.files.some((f) => f.scrollTo)).toBe(false);
		const named = toDiffViewModel(input({ search: { file: "src/b.ts" } }));
		expect(named.current).toBe("src/b.ts");
		expect(named.files.filter((f) => f.scrollTo).map((f) => f.path)).toEqual(["src/b.ts"]);
		expect(named.files.find((f) => f.path === "src/b.ts")?.href).toBe(
			"/threads/thr_1/diff/art_2?file=src%2Fb.ts",
		);
	});

	it("ignores a ?file= the diff doesn't have", () => {
		expect(toDiffViewModel(input({ search: { file: "nope.ts" } })).current).toBe("src/a.ts");
	});

	it("can be on a collapsed file, so its note shows", () => {
		const vm = toDiffViewModel(input({ search: { file: "pnpm-lock.yaml" } }));
		expect(vm.current).toBe("pnpm-lock.yaml");
	});

	it("folds a viewed file: no rows, no height, and the count says so", () => {
		const vm = toDiffViewModel(input({ view: { viewed: ["src/a.ts"] } }));
		const viewed = vm.files.find((f) => f.path === "src/a.ts");
		expect(viewed).toMatchObject({ viewed: true, hunks: [], height: 0 });
		expect(vm.viewedLabel).toBe("Viewed 1/4");
	});

	it("windows the stream: every file has the height its rows take, and only the ones near the current are eager", () => {
		const files = Array.from({ length: 12 }, (_, i) =>
			file(`src/f${String(i).padStart(2, "0")}.ts`, {}, 10),
		);
		const vm = toDiffViewModel(input({ record: record(files), search: { file: "src/f08.ts" } }));
		// 1 hunk header (24px) + 10 context + 1 removed + 1 added lines of 20px
		expect(vm.files.every((f) => f.height === 24 + 12 * 20)).toBe(true);
		expect(vm.files.filter((f) => f.eager).map((f) => f.path)).toEqual([
			"src/f00.ts",
			"src/f01.ts",
			"src/f07.ts",
			"src/f08.ts",
			"src/f09.ts",
		]);
	});

	it("reserves fewer pixels in split, where a removed and an added line share a row", () => {
		const unified = toDiffViewModel(input({ links: page, preferredMode: "unified" }));
		const split = toDiffViewModel(input({ links: page, preferredMode: "split" }));
		const first = (vm: typeof unified) => vm.files[0]?.height ?? 0;
		expect(first(split)).toBe(first(unified) - 20);
	});

	it("marks the hunk named in ?hunk= on the current file only", () => {
		const vm = toDiffViewModel(input({ search: { file: "src/b.ts", hunk: 0 } }));
		expect(vm.files.flatMap((f) => f.hunks.filter((h) => h.current).map(() => f.path))).toEqual([
			"src/b.ts",
		]);
	});

	it("labels the versions and links each", () => {
		const vm = toDiffViewModel(input());
		expect(vm.versionLabel).toBe("v2 of 2");
		expect(vm.versions.map((v) => [v.label, v.current, v.href])).toEqual([
			["v1", false, "/threads/thr_1/diff/art_1"],
			["v2", true, "/threads/thr_1/diff/art_2"],
		]);
	});

	it("in the panel, links stay in the panel and the full page is one link away", () => {
		const vm = toDiffViewModel(input({ links: panel, search: { file: "src/b.ts" } }));
		expect(vm.files[0]?.href).toBe(
			"/channels/dev/threads/thr_1?panel=diff%3Aart_2&file=src%2Fa.ts",
		);
		expect(vm.fullWidthHref).toBe("/threads/thr_1/diff/art_2?file=src%2Fb.ts");
		expect(vm.closeHref).toBe("/channels/dev/threads/thr_1");
		expect(vm.threadHref).toBeNull();
		expect(vm.switcher.map((s) => s.label)).toEqual(["a.ts", "b.ts", "+2 collapsed"]);
	});

	it("keeps an explicit ?mode= on every link", () => {
		const vm = toDiffViewModel(
			input({ links: { ...page, mode: "split" }, search: { mode: "split" } }),
		);
		expect(vm.mode).toBe("split");
		expect(vm.files[0]?.href).toContain("mode=split");
	});
});

describe("effectiveMode", () => {
	it("draws split on the full page, with room", () => {
		expect(effectiveMode("split", page, false)).toEqual({
			mode: "split",
			note: "",
			canSplit: true,
		});
	});

	it("falls back to unified in the panel and says so", () => {
		const result = effectiveMode("split", panel, false);
		expect(result.mode).toBe("unified");
		expect(result.canSplit).toBe(false);
		expect(result.note).toBe("Split needs the full width: showing unified.");
	});

	it("falls back to unified on a phone and says so", () => {
		const result = effectiveMode("split", page, true);
		expect(result.mode).toBe("unified");
		expect(result.note).toBe("Split needs a wider screen: showing unified.");
	});

	it("says nothing when unified was asked for", () => {
		expect(effectiveMode("unified", panel, true).note).toBe("");
	});
});

describe("currentPath and partitionFiles", () => {
	it("falls back to the first collapsed file when everything is collapsed", () => {
		const partition = partitionFiles(record([lockfile, binary]).document);
		expect(partition.stream).toEqual([]);
		expect(currentPath(partition, undefined)).toBe("assets/logo.png");
	});
});

describe("a pull request's diff from GitHub (#445)", () => {
	it("names the pull request after its repo, and says who posted it", () => {
		const base = record([file("src/a.ts")]);
		const pull = {
			...base,
			author: "Hub",
			document: {
				...base.document,
				source: { kind: "pr", repo: "acme/web-app", worktree: null, pr: 812 },
			},
		} as const;
		const vm = toDiffViewModel(input({ record: pull }));
		expect(vm.repo).toBe("acme/web-app#812");
		expect(vm.source).toBe("pull request");
		expect(vm.author).toBe("Posted by Hub");
	});

	it("says how many files GitHub has that the diff doesn't list, with the link", () => {
		const base = record([file("src/a.ts")]);
		const listed = {
			...base,
			document: {
				...base.document,
				omitted: { files: 20, url: "https://github.com/acme/web-app/pull/812/files" },
			},
		};
		expect(toDiffViewModel(input({ record: listed })).omitted).toEqual({
			text: "20 more files are not listed here.",
			linkLabel: "See them on GitHub",
			href: "https://github.com/acme/web-app/pull/812/files",
		});
		expect(toDiffViewModel(input({ record: base })).omitted).toBeNull();
	});

	it("offers a newer version while one exists, and not on the newest", () => {
		const chain = ["art_1", "art_2", "art_3"];
		const on = (id: string, context = page) =>
			toDiffViewModel(
				input({
					record: { ...record([file("src/a.ts")], chain), id },
					links: { ...context, diffId: id },
				}),
			);
		expect(on("art_1").newer).toEqual({
			text: "A newer version of this diff is here: v3.",
			linkLabel: "Open v3",
			href: "/threads/thr_1/diff/art_3",
		});
		expect(on("art_2", panel).newer?.href).toBe("/channels/dev/threads/thr_1?panel=diff%3Aart_3");
		expect(on("art_3").newer).toBeNull();
		expect(toDiffViewModel(input({ record: record([file("src/a.ts")]) })).newer).toBeNull();
	});

	it("shows a withheld file as a warning with its counts and no rows, and a large one with its link", () => {
		const withheld = file("config/prod.ts", {
			hunks: [],
			additions: 4,
			deletions: 1,
			collapsed: { reason: "withheld", lines: null, url: null },
		});
		const large = file("data/export.json", {
			hunks: [],
			collapsed: {
				reason: "large",
				lines: 4812,
				url: "https://github.com/acme/web-app/pull/812/files#diff-1",
			},
		});
		const vm = toDiffViewModel(input({ record: record([file("src/a.ts"), withheld, large]) }));
		expect(vm.files.map((f) => f.path)).toEqual(["src/a.ts"]);
		const [first, second] = vm.collapsedFiles;
		expect(first).toMatchObject({
			path: "config/prod.ts",
			additions: "+4",
			deletions: "−1",
			hunks: [],
			note: { text: "Withheld: a secret was detected", tone: "warning", link: null },
		});
		expect(second?.note?.link).toEqual({
			label: "View on GitHub",
			href: "https://github.com/acme/web-app/pull/812/files#diff-1",
		});
	});
});
