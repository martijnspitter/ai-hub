import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { knownReposLoaded } from "../../store/repos.slice";
import { createListKnownReposHandler, ListKnownReposCommand } from "../list-known-repos.command";

describe("ListKnownReposCommand handler", () => {
	it("is the remote list_known_repos command", () => {
		expect(ListKnownReposCommand()).toMatchObject({ type: "list_known_repos", kind: "remote" });
	});

	it("reads the repos and dispatches them once", async () => {
		const dispatched: UnknownAction[] = [];
		const repos = ["github.com/acme/api", "github.com/acme/api"];
		const result = await createListKnownReposHandler({ listKnownRepos: async () => repos })(
			ListKnownReposCommand(),
			{ dispatch: (a) => dispatched.push(a) },
		);
		expect(result).toEqual(repos);
		expect(dispatched).toEqual([knownReposLoaded(repos)]);
	});
});
