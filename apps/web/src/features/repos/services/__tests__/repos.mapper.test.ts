import { describe, expect, it } from "vitest";
import { repoChoices, toRepoViewData } from "../repos.mapper";

describe("repoChoices", () => {
	it("lists each repo once, by its short name, with the current one even when no runner reports it", () => {
		const choices = repoChoices(
			["github.com/acme/web-app", "github.com/acme/api", "github.com/acme/web-app"],
			"github.com/acme/old",
		);
		expect(choices).toEqual([
			{ repo: "github.com/acme/api", label: "acme/api" },
			{ repo: "github.com/acme/old", label: "acme/old" },
			{ repo: "github.com/acme/web-app", label: "acme/web-app" },
		]);
	});

	it("shows the whole remote of two repos that share a short name", () => {
		expect(repoChoices(["github.com/acme/api", "gitlab.com/acme/api"], "")).toEqual([
			{ repo: "github.com/acme/api", label: "github.com/acme/api" },
			{ repo: "gitlab.com/acme/api", label: "gitlab.com/acme/api" },
		]);
	});

	it("never offers a blank repo", () => {
		expect(repoChoices(["", " "], "")).toEqual([]);
	});
});

describe("toRepoViewData", () => {
	const channel = { kind: "channel", channelId: "spc_1" } as const;

	it("is loading or failed while the repos are unread", () => {
		expect(toRepoViewData({ known: null, current: "", target: channel, state: "loading" })).toEqual(
			{ state: "loading", items: [] },
		);
		expect(
			toRepoViewData({ known: null, current: "", target: channel, state: "failed" }).state,
		).toBe("failed");
	});

	it("marks the channel's current repo and ends with No repo, each running channel.setRepo", () => {
		const data = toRepoViewData({
			known: ["github.com/acme/web-app", "github.com/acme/api"],
			current: "github.com/acme/web-app",
			target: channel,
			state: "ready",
		});
		expect(data.items.map((item) => item.label)).toEqual(["acme/api", "acme/web-app", "No repo"]);
		expect(data.items[0]?.hint).toBe("github.com/acme/api");
		expect(data.items[1]?.hint).toBe("github.com/acme/web-app · current");
		expect(data.items[1]?.actions.primary).toMatchObject({
			actionId: "channel.setRepo",
			data: { channelId: "spc_1", repo: "github.com/acme/web-app" },
		});
		expect(data.items[2]?.actions.primary.data).toEqual({ channelId: "spc_1", repo: "" });
	});

	it("marks No repo when the channel has none", () => {
		const data = toRepoViewData({
			known: ["github.com/acme/api"],
			current: "",
			target: channel,
			state: "ready",
		});
		expect(data.items.at(-1)?.hint).toBe("Current: no repo");
	});

	it("the New thread form of a channel chooses among repos only and runs newThread.setRepo (#769)", () => {
		const data = toRepoViewData({
			known: ["github.com/acme/api"],
			current: "github.com/acme/web-app",
			target: { kind: "newThread", channel: "dev" },
			state: "ready",
		});
		expect(data.items.map((item) => item.id)).toEqual([
			"github.com/acme/api",
			"github.com/acme/web-app",
		]);
		expect(data.items[0]?.actions.primary).toMatchObject({
			actionId: "newThread.setRepo",
			data: { channelName: "dev", repo: "github.com/acme/api" },
		});
	});
});
