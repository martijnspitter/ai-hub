import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { pullRequestDiffActions } from "../pull-request-diff.action";

const [view] = pullRequestDiffActions;
if (!view) {
	throw new Error("no action");
}

describe("pullRequest.viewDiff (#445)", () => {
	it("applies while a pull request's tag is current", () => {
		expect(view.where).toBe("pull-request");
	});

	it("asks the hub for the diff of the pull request, and opens it once it is there", () => {
		expect(
			view.command(
				contextOf({
					threadId: "msg_1",
					link: "acme/web-app#812",
					threadPath: "/channels/dev/threads/msg_1",
					narrow: "false",
				}),
			),
		).toMatchObject({
			type: "get_pull_request_diff",
			payload: {
				threadId: "msg_1",
				link: "acme/web-app#812",
				threadPath: "/channels/dev/threads/msg_1",
				narrow: false,
			},
			meta: { thenOpen: true },
		});
	});

	it("opens on its own page on a phone, and where the thread's path is not known", () => {
		expect(
			view.command(contextOf({ threadId: "msg_1", link: "a/b#1", narrow: "true" })),
		).toMatchObject({ payload: { threadPath: "", narrow: true } });
	});

	it("needs a thread and a link", () => {
		expect(view.command(contextOf({ link: "acme/web-app#812" }))).toBeNull();
		expect(view.command(contextOf({ threadId: "msg_1" }))).toBeNull();
	});
});
