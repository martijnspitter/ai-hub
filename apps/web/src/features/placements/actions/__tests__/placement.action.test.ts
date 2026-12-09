import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { SetRunnerPlacementCommand } from "../../commands/set-runner-placement.command";
import { placementActions } from "../placement.action";

describe("settings.runner.placement", () => {
	const [place] = placementActions;
	const base = { runnerId: "run_a", repoId: "repo_web" };

	it("chooses a folder", () => {
		expect(place?.command(contextOf({ ...base, mode: "folder", folder: "~/src/web" }))).toEqual(
			SetRunnerPlacementCommand({ ...base, mode: "folder", folder: "~/src/web" }),
		);
	});

	it("chooses automatic, with no folder", () => {
		expect(place?.command(contextOf({ ...base, mode: "automatic" }))).toEqual(
			SetRunnerPlacementCommand({ ...base, mode: "automatic", folder: "" }),
		);
	});

	it("creates nothing without a runner, a repo, a known mode or, for a folder, the folder", () => {
		expect(place?.command(emptyActionContext)).toBeNull();
		expect(place?.command(contextOf({ repoId: "repo_web", mode: "automatic" }))).toBeNull();
		expect(place?.command(contextOf({ runnerId: "run_a", mode: "automatic" }))).toBeNull();
		expect(place?.command(contextOf({ ...base, mode: "folder" }))).toBeNull();
		expect(place?.command(contextOf({ ...base, mode: "elsewhere", folder: "/x" }))).toBeNull();
	});
});
