import { describe, expect, it } from "vitest";
import type { Artifact } from "@/features/designs";
import type { ComparisonFailure } from "../../types/diff-comparison.types";
import { initialDiffComparison } from "../../types/diff-comparison.types";
import { commandIn, toDiffComparisonViewModel } from "../diff-comparison.mapper";

const chain = ["art_1", "art_2", "art_3"];

const art = (id: string, extra: Partial<Artifact> = {}): Artifact => ({
	id,
	kind: "diff",
	threadId: "msg_root",
	author: { id: "agt_anna", displayName: "Anna's agent" },
	name: "Fix the login redirect",
	rationale: null,
	mediaType: "application/vnd.ai-hub.diff+json",
	size: 1,
	sha256: id,
	supersedes: null,
	revision: `sha-${id}`,
	compare: null,
	versions: chain,
	withdrawnAt: null,
	createdAt: "2026-12-18T10:41:00Z",
	contentUrl: `/v1/artifacts/${id}/content`,
	...extra,
});

const known = (...artifacts: Artifact[]) => Object.fromEntries(artifacts.map((a) => [a.id, a]));
const hrefOf = (id: string) => `/threads/msg_root/diff/${id}`;
const base = { state: initialDiffComparison, pending: false, narrow: false, hrefOf };

describe("toDiffComparisonViewModel: the picker (#849)", () => {
	const all = known(art("art_1"), art("art_2"), art("art_3"));

	it("offers the versions before the one on screen, not itself and not a later one", () => {
		const { picker } = toDiffComparisonViewModel({ ...base, artifact: all.art_2, artifacts: all });
		expect(picker?.label).toBe("Compare with");
		expect(picker?.options).toEqual([{ id: "art_1", label: "v1", disabled: false }]);
		const third = toDiffComparisonViewModel({ ...base, artifact: all.art_3, artifacts: all });
		expect(third.picker?.options.map((option) => option.label)).toEqual(["v1", "v2"]);
	});

	it("has nothing to offer on the first version, or a diff with no chain", () => {
		expect(toDiffComparisonViewModel({ ...base, artifact: all.art_1, artifacts: all }).picker).toBe(
			null,
		);
		const lone = art("art_x", { versions: ["art_x"] });
		expect(
			toDiffComparisonViewModel({ ...base, artifact: lone, artifacts: known(lone) }).picker,
		).toBe(null);
	});

	it("shows an earlier version with no commit (a worktree diff) disabled, saying so", () => {
		const worktree = known(art("art_1", { revision: null }), art("art_2"), art("art_3"));
		const { picker } = toDiffComparisonViewModel({
			...base,
			artifact: worktree.art_3,
			artifacts: worktree,
		});
		expect(picker?.options).toEqual([
			{ id: "art_1", label: "v1 · no commit", disabled: true },
			{ id: "art_2", label: "v2", disabled: false },
		]);
	});

	it("disables every version when the one on screen has no commit, and says which", () => {
		const worktree = known(art("art_1"), art("art_2", { revision: null }));
		const { picker } = toDiffComparisonViewModel({
			...base,
			artifact: worktree.art_2,
			artifacts: worktree,
		});
		expect(picker?.options).toEqual([
			{ id: "art_1", label: "v1 · v2 has no commit", disabled: true },
		]);
	});

	it("disables a version it has not read, and shows the picker waiting for the hub, a sheet on a phone, open", () => {
		const unread = known(art("art_2"));
		expect(
			toDiffComparisonViewModel({ ...base, artifact: unread.art_2, artifacts: unread }).picker
				?.options,
		).toEqual([{ id: "art_1", label: "v1 · no commit", disabled: true }]);
		const picker = toDiffComparisonViewModel({
			...base,
			artifact: all.art_2,
			artifacts: all,
			pending: true,
			narrow: true,
			state: { open: true, failure: null },
		}).picker;
		expect(picker).toMatchObject({ pending: true, sheet: true, open: true });
	});

	it("is not for a design", () => {
		const design = art("art_d", { kind: "design" });
		expect(
			toDiffComparisonViewModel({ ...base, artifact: design, artifacts: known(design) }),
		).toEqual({ picker: null, header: null, chain: null, problem: null });
	});
});

describe("toDiffComparisonViewModel: an open comparison (#849)", () => {
	const comparison = art("art_cmp", {
		versions: ["art_cmp"],
		revision: "sha-art_2",
		compare: { from: "art_1", to: "art_2" },
	});
	const pair = ["art_1", "art_2"];
	const all = known(art("art_1", { versions: pair }), art("art_2", { versions: pair }), comparison);

	it("says what it is and leads back to the later version in full, with one line on comments", () => {
		const { header } = toDiffComparisonViewModel({ ...base, artifact: comparison, artifacts: all });
		expect(header).toEqual({
			title: "Changes since v1",
			note: "Comments stay on their versions: open v2 to read or write them.",
			backLabel: "Show v2 in full",
			backHref: "/threads/msg_root/diff/art_2",
		});
	});

	it("shows the chain of the later version, 'v1 → v2', and the picker with the one shown marked", () => {
		const vm = toDiffComparisonViewModel({ ...base, artifact: comparison, artifacts: all });
		expect(vm.chain?.versionLabel).toBe("v1 → v2");
		expect(vm.chain?.versions.map((v) => [v.label, v.href])).toEqual([
			["v1", "/threads/msg_root/diff/art_1"],
			["v2", "/threads/msg_root/diff/art_2"],
		]);
		expect(vm.chain?.newer).toBeNull();
		expect(vm.picker?.label).toBe("Compare with v1");
		expect(vm.picker?.options).toEqual([{ id: "art_1", label: "v1 · showing", disabled: false }]);
	});

	it("offers the version a push added, a link and nothing more: the comparison stays", () => {
		const pushed = known(art("art_1", { versions: [...chain] }), art("art_2"), comparison);
		const { chain: shown } = toDiffComparisonViewModel({
			...base,
			artifact: comparison,
			artifacts: pushed,
		});
		expect(shown?.versions.map((v) => v.label)).toEqual(["v1", "v2", "v3"]);
		expect(shown?.newer?.href).toBe("/threads/msg_root/diff/art_3");
		expect(shown?.versionLabel).toBe("v1 → v2");
	});

	it("does not guess a version number before the later version has been read", () => {
		const vm = toDiffComparisonViewModel({
			...base,
			artifact: comparison,
			artifacts: known(comparison),
		});
		expect(vm.header).toMatchObject({
			title: "Changes since an earlier version",
			backLabel: "Show the later version in full",
			backHref: "/threads/msg_root/diff/art_2",
		});
		expect(vm.chain?.versionLabel).toBe("Changes");
		expect(vm.picker).toBeNull();
	});

	it("is no comparison on a full version", () => {
		const vm = toDiffComparisonViewModel({ ...base, artifact: all.art_2, artifacts: all });
		expect(vm.header).toBeNull();
		expect(vm.chain).toBeNull();
	});
});

describe("toDiffComparisonViewModel: the hub's refusals in place (#849)", () => {
	const all = known(art("art_1"), art("art_2"));
	const problemOf = (failure: ComparisonFailure) =>
		toDiffComparisonViewModel({
			...base,
			artifact: all.art_2,
			artifacts: all,
			state: { open: false, failure },
		}).problem;
	const refused = (code: string, hint: string, title = "Refused"): ComparisonFailure => ({
		from: "art_1",
		code,
		title,
		hint,
	});

	it("says nothing while nothing was refused", () => {
		expect(
			toDiffComparisonViewModel({ ...base, artifact: all.art_2, artifacts: all }).problem,
		).toBe(null);
	});

	it("gives each code its words and the hub's hint, with no remedy of its own", () => {
		for (const [code, title] of [
			[
				"comparison_history_rewritten",
				"History was rewritten between these versions (a force-push or a rebase).",
			],
			["comparison_needs_commits", "A version has no commit to compare."],
			["invalid_comparison", "Those aren't two different versions of this diff."],
		] as const) {
			expect(problemOf(refused(code, "The hub's hint."))).toEqual({
				title,
				hint: "The hub's hint.",
				command: null,
				remedy: null,
				from: "art_1",
			});
		}
	});

	it("hands over the command of a local range, to copy", () => {
		const hint =
			"Post the change by hand from a checkout: `hub diff post --range art_1..art_2` (a diff of the two heads).";
		expect(problemOf(refused("comparison_not_available", hint))).toMatchObject({
			title: "The hub can't compare these versions.",
			command: "hub diff post --range art_1..art_2",
			remedy: null,
		});
	});

	it("leads to Connections when GitHub is not connected, and offers a retry when it can't be reached", () => {
		expect(problemOf(refused("github_not_connected", "Ask an admin."))).toMatchObject({
			title: "GitHub isn't connected to this hub.",
			remedy: "connections",
		});
		expect(problemOf(refused("github_unavailable", "Try again."))).toMatchObject({
			remedy: "retry",
		});
	});

	it("uses the hub's title for a code it has no words for, and an empty hint when there is none", () => {
		expect(
			problemOf({ from: "art_1", code: "something_new", title: "Something new", hint: null }),
		).toMatchObject({ title: "Something new", hint: "" });
	});
});

describe("commandIn", () => {
	it("is the first thing between backticks", () => {
		expect(commandIn("Run `hub diff post --range a..b` now, not `this`.")).toBe(
			"hub diff post --range a..b",
		);
		expect(commandIn("Nothing to run.")).toBeNull();
	});
});
