import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { commitDiffActions } from "../commit-diff.action";

const [view] = commitDiffActions;
if (!view) {
	throw new Error("no action");
}

describe("commit.viewDiff (#850)", () => {
	it("applies while a commit's tag is current", () => {
		expect(view.where).toBe("commit");
	});

	it("asks the hub for the diff of the commit, and opens it once it is there", () => {
		expect(
			view.command(
				contextOf({
					threadId: "msg_1",
					link: "acme/web-app@4e1c9d2",
					threadPath: "/channels/dev/threads/msg_1",
					narrow: "false",
				}),
			),
		).toMatchObject({
			type: "get_commit_diff",
			payload: {
				threadId: "msg_1",
				link: "acme/web-app@4e1c9d2",
				threadPath: "/channels/dev/threads/msg_1",
				narrow: false,
			},
			meta: { thenOpen: true },
		});
	});

	it("opens on its own page on a phone, and where the thread's path is not known", () => {
		expect(
			view.command(contextOf({ threadId: "msg_1", link: "a/b@4e1c9d2", narrow: "true" })),
		).toMatchObject({ payload: { threadPath: "", narrow: true } });
	});

	it("needs a thread and a link", () => {
		expect(view.command(contextOf({ link: "acme/web-app@4e1c9d2" }))).toBeNull();
		expect(view.command(contextOf({ threadId: "msg_1" }))).toBeNull();
	});
});
