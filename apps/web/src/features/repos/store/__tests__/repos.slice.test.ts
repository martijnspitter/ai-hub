import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { knownReposLoaded, reposReducer } from "../repos.slice";

describe("repos slice", () => {
	it("starts unread, keeps what was read and forgets it on sign out", () => {
		const start = reposReducer(undefined, { type: "init" });
		expect(start.known).toBeNull();
		const read = reposReducer(start, knownReposLoaded(["github.com/acme/api"]));
		expect(read.known).toEqual(["github.com/acme/api"]);
		expect(reposReducer(read, signedOut()).known).toBeNull();
	});
});
