import { describe, expect, it } from "vitest";
import type { OrgRepo } from "../../types/repos.types";
import { toRemovalDialog, toRepoRows, toSuggestionRows } from "../repos-settings.mapper";

const web: OrgRepo = {
	id: "repo_web",
	remote: "github.com/acme/web-app",
	name: "Web app",
	defaultBranch: "main",
	addedBy: "usr_anna",
	addedAt: "2026-12-01T10:00:00Z",
};

describe("toRepoRows", () => {
	it("shows the short remote, the whole one as a hint, the branch, who added it and when", () => {
		expect(toRepoRows([web], { usr_anna: "Anna" })).toEqual([
			{
				id: "repo_web",
				name: "Web app",
				label: "acme/web-app",
				remote: "github.com/acme/web-app",
				defaultBranch: "main",
				added: "Added by Anna · Dec 1, 2026",
				addedAt: "2026-12-01T10:00:00Z",
				removeLabel: "Remove acme/web-app from the list",
				removeData: {
					repoId: "repo_web",
					remote: "github.com/acme/web-app",
					label: "acme/web-app",
				},
			},
		]);
	});

	it("leaves out the name of someone it doesn't know", () => {
		expect(toRepoRows([web], {})[0]?.added).toBe("Added Dec 1, 2026");
	});

	it("shows the whole remote of two repos on two hosts that share a short name", () => {
		const other = { ...web, id: "repo_other", remote: "gitlab.com/acme/web-app" };
		expect(toRepoRows([web, other], {}).map((row) => row.label)).toEqual([
			"github.com/acme/web-app",
			"gitlab.com/acme/web-app",
		]);
	});
});

describe("toSuggestionRows", () => {
	it("names the agents that report each repo", () => {
		expect(
			toSuggestionRows([
				{
					remote: "github.com/acme/api",
					reportedBy: [
						{ id: "agt_a", name: "Anna's agent" },
						{ id: "agt_b", name: "Bob's agent" },
					],
				},
			]),
		).toEqual([
			{
				remote: "github.com/acme/api",
				label: "acme/api",
				reportedBy: "Reported by Anna's agent, Bob's agent",
				addLabel: "Add acme/api to the list",
			},
		]);
	});
});

describe("toRemovalDialog", () => {
	it("says that channels and threads keep the reference and read it as removed", () => {
		const dialog = toRemovalDialog({ id: "repo_web", remote: web.remote, label: "acme/web-app" });
		expect(dialog.title).toBe("Remove acme/web-app from the list?");
		expect(dialog.description).toContain("keep it and show it as removed");
	});
	it("is empty while nothing is asked", () => {
		expect(toRemovalDialog(null)).toEqual({ title: "", description: "" });
	});
});
