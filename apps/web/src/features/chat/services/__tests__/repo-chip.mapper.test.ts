import { describe, expect, it } from "vitest";
import { repoToSend, toRepoChip } from "../repo-chip.mapper";

describe("toRepoChip", () => {
	it("shows the channel's repo until another is chosen, in its short form", () => {
		expect(toRepoChip("", "github.com/acme/web-app")).toMatchObject({
			repo: "github.com/acme/web-app",
			label: "Repo: acme/web-app",
		});
		expect(toRepoChip("github.com/acme/api", "github.com/acme/web-app")).toMatchObject({
			repo: "github.com/acme/api",
			label: "Repo: acme/api",
		});
	});

	it("says none when neither has one", () => {
		expect(toRepoChip("", "")).toMatchObject({ repo: "", label: "Repo: none" });
	});
});

describe("repoToSend", () => {
	it("sends only a repo that was chosen and differs from the channel's", () => {
		expect(repoToSend("github.com/acme/api", "github.com/acme/web-app")).toBe(
			"github.com/acme/api",
		);
		expect(repoToSend("github.com/acme/api", "")).toBe("github.com/acme/api");
		expect(repoToSend("github.com/acme/web-app", "github.com/acme/web-app")).toBeUndefined();
		expect(repoToSend("", "github.com/acme/web-app")).toBeUndefined();
	});
});
