import { describe, expect, it } from "vitest";
import { linearIssueOf, toLinearIssueViewData } from "../linear-issue.mapper";

describe("linearIssueOf", () => {
	it("takes a key in any case, with spaces around it", () => {
		expect(linearIssueOf("ENG-1234")).toBe("ENG-1234");
		expect(linearIssueOf("  eng-12 ")).toBe("ENG-12");
	});

	it("takes the key of an issue's Linear URL", () => {
		expect(linearIssueOf("https://linear.app/acme/issue/ENG-1234/fix-the-login-redirect")).toBe(
			"ENG-1234",
		);
		expect(linearIssueOf("https://linear.app/acme/issue/eng-7")).toBe("ENG-7");
	});

	it("leaves out anything else: other hosts, other pages, words", () => {
		expect(linearIssueOf("https://example.com/acme/issue/ENG-1234")).toBeNull();
		expect(linearIssueOf("http://linear.app/acme/issue/ENG-1234")).toBeNull();
		expect(linearIssueOf("https://linear.app/acme/project/ENG-1234")).toBeNull();
		expect(linearIssueOf("ENG-0")).toBeNull();
		expect(linearIssueOf("fix the login")).toBeNull();
		expect(linearIssueOf("")).toBeNull();
	});
});

describe("toLinearIssueViewData", () => {
	it("is idle until something is typed", () => {
		expect(toLinearIssueViewData("  ", "link", { threadId: "msg_1" })).toEqual({
			state: "idle",
			items: [],
		});
	});

	it("has one row for the issue, that runs the link action on the thread", () => {
		const data = toLinearIssueViewData("eng-1234", "link", {
			threadId: "msg_1",
			linearConnected: "true",
		});
		expect(data.items).toEqual([
			expect.objectContaining({
				id: "ENG-1234",
				label: "Link ENG-1234 to this thread",
				actions: {
					primary: {
						actionId: "references.link",
						data: { threadId: "msg_1", linearConnected: "true", issue: "ENG-1234" },
						label: "linear.link.row",
					},
				},
			}),
		]);
	});

	it("starts a thread in the channel for the create view", () => {
		const [item] = toLinearIssueViewData("ENG-9", "create", {
			channelId: "chn_1",
			channelName: "dev",
			linearConnected: "true",
		}).items;
		expect(item?.actions.primary).toMatchObject({
			actionId: "references.createThread",
			data: { channelId: "chn_1", channelName: "dev", linearConnected: "true", issue: "ENG-9" },
		});
	});

	it("has no row for text that names no issue, or when there is no thread or channel to act on", () => {
		expect(toLinearIssueViewData("hello", "link", { threadId: "msg_1" })).toEqual({
			state: "ready",
			items: [],
		});
		expect(toLinearIssueViewData("ENG-1", "link", {})).toEqual({ state: "ready", items: [] });
		// Linear is not connected: nothing to offer.
		expect(toLinearIssueViewData("ENG-1", "link", { threadId: "msg_1" })).toEqual({
			state: "ready",
			items: [],
		});
	});
});
