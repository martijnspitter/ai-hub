import { describe, expect, it } from "vitest";
import type { Runner } from "@/features/agent";
import type { OrgRepo } from "@/features/repos";
import type { RunnerPlacement } from "../../types/placements.types";
import { toRunnerSections } from "../placements.mapper";

const laptop: Runner = {
	id: "run_a",
	name: "anna-mbp",
	presence: "idle",
	presenceChangedAt: "2026-12-09T10:00:00Z",
	harnesses: ["pi"],
	repos: ["github.com/acme/web-app"],
	canServe: ["github.com/acme/web-app", "github.com/acme/api"],
	managedClonesBytes: 482_344_960,
	isolation: { name: "none", version: "" },
	keepAwake: false,
	keepingAwake: false,
	canOpenViews: [],
	version: "",
	healthy: false,
	checks: [],
	lastSeenAt: null,
};
const repo = (id: string, remote: string): OrgRepo => ({
	id,
	remote,
	name: id,
	defaultBranch: "main",
	addedBy: "usr_anna",
	addedAt: "2026-12-01T10:00:00Z",
});
const web = repo("repo_web", "github.com/acme/web-app");
const api = repo("repo_api", "github.com/acme/api");
const docs = repo("repo_docs", "github.com/acme/docs");
const placed = (over: Partial<RunnerPlacement> & { repoId: string }): RunnerPlacement => ({
	mode: "automatic",
	folder: null,
	check: null,
	checkedAt: null,
	...over,
});
const sections = (
	placements: RunnerPlacement[],
	drafts?: Record<string, { mode: "automatic" | "folder"; folder: string }>,
	runner: Runner = laptop,
) =>
	toRunnerSections(
		[runner],
		[web, api, docs],
		{ run_a: Object.fromEntries(placements.map((p) => [p.repoId, p])) },
		drafts,
		false,
	);
const rowOf = (s: ReturnType<typeof sections>, id: string) => {
	const row = s[0]?.rows.find((r) => r.repoId === id);
	if (!row) {
		throw new Error(`no row ${id}`);
	}
	return row;
};

describe("toRunnerSections", () => {
	it("is one section per runner with a row per org repo, Automatic by default", () => {
		const s = sections([]);
		expect(s).toHaveLength(1);
		expect(s[0]).toMatchObject({
			name: "anna-mbp",
			presence: "idle",
			disk: "Clones the daemon made use 460 MB on this computer.",
			placementsStatus: "ready",
		});
		expect(s[0]?.rows.map((r) => [r.label, r.mode, r.check])).toEqual([
			["acme/web-app", "automatic", null],
			["acme/api", "automatic", null],
			["acme/docs", "automatic", null],
		]);
	});

	it("says whether the repo is checked out, will be cloned or can't be used yet", () => {
		const s = sections([]);
		expect(rowOf(s, "repo_web").checkout.text).toBe("Checked out");
		expect(rowOf(s, "repo_api").checkout.text).toBe("Cloned at the first wake");
		expect(rowOf(s, "repo_docs").checkout.text).toBe("Not available yet");
	});

	it("says no clones yet when the daemon has none", () => {
		expect(sections([], undefined, { ...laptop, managedClonesBytes: 0 })[0]?.disk).toBe(
			"No clones made by the daemon yet.",
		);
	});

	it("shows a saved folder with a pending check until the daemon reports, worded for the runner's presence", () => {
		const folder = placed({ repoId: "repo_web", mode: "folder", folder: "/Users/anna/src/web" });
		const row = rowOf(sections([folder]), "repo_web");
		expect(row).toMatchObject({ mode: "folder", folder: "/Users/anna/src/web", canSave: false });
		expect(row.check).toMatchObject({ state: "pending" });
		expect(row.check?.text).toBe("Waiting for the daemon to check this folder…");
		const offline = rowOf(
			sections([folder], undefined, { ...laptop, presence: "offline" }),
			"repo_web",
		);
		expect(offline.check?.text).toMatch(/offline/);
	});

	it.each([
		["ok", "ok", "The daemon found a checkout of this repo there."],
		["not_found", "problem", "The daemon found no such folder on that computer."],
		["not_a_repo", "problem", "That folder is not a git repository."],
		["different_remote", "problem", "That folder is a checkout of a different repo."],
	] as const)("words the daemon's check %s", (check, state, text) => {
		const row = rowOf(
			sections([placed({ repoId: "repo_web", mode: "folder", folder: "/x", check })]),
			"repo_web",
		);
		expect(row.check).toMatchObject({ state, text });
	});

	it("makes a row the daemon's environment names read-only", () => {
		const row = rowOf(sections([placed({ repoId: "repo_web", check: "environment" })]), "repo_web");
		expect(row).toMatchObject({ readOnly: true, canSave: false });
		expect(row.check).toMatchObject({ state: "environment" });
	});

	it("offers Save for a typed folder that differs from the saved one, and hides the stale check while it does", () => {
		const saved = placed({
			repoId: "repo_web",
			mode: "folder",
			folder: "/old",
			check: "not_found",
		});
		const key = "run_a/repo_web";
		const typed = rowOf(
			sections([saved], { [key]: { mode: "folder", folder: " /new " } }),
			"repo_web",
		);
		expect(typed).toMatchObject({ canSave: true, check: null });
		expect(typed.saveData).toEqual({
			runnerId: "run_a",
			repoId: "repo_web",
			mode: "folder",
			folder: "/new",
		});
		const same = rowOf(
			sections([saved], { [key]: { mode: "folder", folder: "/old" } }),
			"repo_web",
		);
		expect(same.canSave).toBe(false);
		expect(same.check).toMatchObject({ state: "problem" });
	});

	it("a repo switched to This folder with nothing typed can't be saved yet", () => {
		const row = rowOf(
			sections([], { "run_a/repo_api": { mode: "folder", folder: "" } }),
			"repo_api",
		);
		expect(row).toMatchObject({ mode: "folder", canSave: false, check: null });
	});

	it("tells a runner whose repos weren't read yet, and failed", () => {
		const loading = toRunnerSections([laptop], [web], {}, undefined, false);
		expect(loading[0]).toMatchObject({ placementsStatus: "loading", rows: [] });
		expect(toRunnerSections([laptop], [web], {}, undefined, true)[0]?.placementsStatus).toBe(
			"failed",
		);
	});

	it("shows the whole remote where two hosts share a short name", () => {
		const other = repo("repo_gl", "gitlab.com/acme/web-app");
		const s = toRunnerSections([laptop], [web, other], { run_a: {} }, undefined, false);
		expect(s[0]?.rows.map((r) => r.label)).toEqual([
			"github.com/acme/web-app",
			"gitlab.com/acme/web-app",
		]);
	});
});
