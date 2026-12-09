import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IReposAdapter } from "../../adapters/repos.adapter";
import { AddRepoCommand, createAddRepoHandler } from "../add-repo.command";

const unused = () => Promise.reject(new Error("unused"));

describe("AddRepoCommand handler", () => {
	it("is the remote add_repo command", () => {
		expect(withIdempotencyKey(AddRepoCommand({ remote: "x/y" }), "k")).toMatchObject({
			type: "add_repo",
			kind: "remote",
		});
	});

	it("adds the repo with the command's idempotency key and dispatches nothing: repo.added arrives on the stream", async () => {
		const sent: unknown[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: IReposAdapter = {
			listOrgRepos: unused,
			listRepoSuggestions: unused,
			listPeople: unused,
			removeRepo: unused,
			addRepo: async (input, key) => {
				sent.push({ input, key });
			},
		};
		await createAddRepoHandler(adapter)(
			withIdempotencyKey(AddRepoCommand({ remote: "github.com/acme/api", name: "API" }), "k1"),
			{ dispatch: (a) => dispatched.push(a) },
		);
		expect(sent).toEqual([{ input: { remote: "github.com/acme/api", name: "API" }, key: "k1" }]);
		expect(dispatched).toEqual([]);
	});
});
