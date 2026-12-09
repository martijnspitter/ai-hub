import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { AddRepoCommand } from "../../commands/add-repo.command";
import { ChangeRepoRemovalCommand } from "../../commands/change-repo-removal.command";
import { RemoveRepoCommand } from "../../commands/remove-repo.command";
import { reposActions } from "../repos.action";

const byId = (id: string) => reposActions.find((action) => action.id === id);

describe("repos actions", () => {
	it("adds a repo from its remote, with the name and branch only when given", () => {
		expect(byId("repos.add")?.command(contextOf({ remote: "github.com/acme/api" }))).toEqual(
			AddRepoCommand({ remote: "github.com/acme/api" }),
		);
		expect(
			byId("repos.add")?.command(
				contextOf({ remote: "git@github.com:acme/api.git", name: "API", defaultBranch: "trunk" }),
			),
		).toEqual(
			AddRepoCommand({
				remote: "git@github.com:acme/api.git",
				name: "API",
				defaultBranch: "trunk",
			}),
		);
		expect(byId("repos.add")?.command(emptyActionContext)).toBeNull();
	});

	it("asks before it removes, and removes by id once confirmed", () => {
		expect(
			byId("repos.askRemove")?.command(
				contextOf({
					scope: "s1",
					repoId: "repo_1",
					remote: "github.com/acme/api",
					label: "acme/api",
				}),
			),
		).toEqual(
			ChangeRepoRemovalCommand({
				scope: "s1",
				removal: { id: "repo_1", remote: "github.com/acme/api", label: "acme/api" },
			}),
		);
		expect(byId("repos.cancelRemove")?.command(contextOf({ scope: "s1" }))).toEqual(
			ChangeRepoRemovalCommand({ scope: "s1", removal: null }),
		);
		expect(byId("repos.remove")?.command(contextOf({ repoId: "repo_1" }))).toEqual(
			RemoveRepoCommand({ id: "repo_1" }),
		);
		expect(byId("repos.remove")?.command(emptyActionContext)).toBeNull();
	});
});
