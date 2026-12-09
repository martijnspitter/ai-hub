import { describe, expect, it } from "vitest";
import { toChannelRepoTag, toThreadRepoLine } from "../repo-tag.mapper";

describe("toChannelRepoTag", () => {
	it("shows the repo in short form with what the channel's threads do", () => {
		expect(toChannelRepoTag("github.com/acme/web", false)).toMatchObject({
			label: "acme/web",
			hint: "Threads in this channel work in acme/web",
			repo: "github.com/acme/web",
		});
	});

	it("offers to set one to a member, and shows nothing to a viewer who can't", () => {
		expect(toChannelRepoTag("", true)?.label).toBe("No repo · Set repo");
		expect(toChannelRepoTag("", false)).toBeNull();
	});
});

describe("toThreadRepoLine", () => {
	it("says where the thread will work once another repo is chosen", () => {
		expect(toThreadRepoLine("github.com/acme/api")?.text).toBe("This thread will work in acme/api");
		expect(toThreadRepoLine("")).toBeNull();
	});
});
