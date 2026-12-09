import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { IReposAdapter } from "../../adapters/repos.adapter";
import { createRemoveRepoHandler, RemoveRepoCommand } from "../remove-repo.command";

const unused = () => Promise.reject(new Error("unused"));

describe("RemoveRepoCommand handler", () => {
	it("is the remote remove_repo command", () => {
		expect(RemoveRepoCommand({ id: "repo_1" })).toMatchObject({
			type: "remove_repo",
			kind: "remote",
		});
	});

	it("removes the repo by id and dispatches nothing: repo.removed arrives on the stream", async () => {
		const removed: string[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: IReposAdapter = {
			listOrgRepos: unused,
			listRepoSuggestions: unused,
			listPeople: unused,
			addRepo: unused,
			removeRepo: async (id) => {
				removed.push(id);
			},
		};
		await createRemoveRepoHandler(adapter)(RemoveRepoCommand({ id: "repo_web" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(removed).toEqual(["repo_web"]);
		expect(dispatched).toEqual([]);
	});
});
