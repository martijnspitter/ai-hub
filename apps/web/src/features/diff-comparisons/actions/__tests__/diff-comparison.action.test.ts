import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { diffComparisonActions } from "../diff-comparison.action";

const [compareWith, compare] = diffComparisonActions;
if (!compareWith || !compare) {
	throw new Error("no actions");
}

describe("diff.compareWith (#849)", () => {
	it("applies in a diff and has a key", () => {
		expect(compareWith.where).toBe("diff");
		expect(compareWith.keybinding).toBe("shift+v");
	});

	it("opens the picker of the diff on screen, as one local command", () => {
		expect(compareWith.command(contextOf({ compareDiffId: "art_2" }))).toMatchObject({
			type: "change_diff_comparison",
			payload: { diffId: "art_2", change: { kind: "open", open: true } },
		});
	});

	it("is not there when the diff has nothing to compare with", () => {
		expect(compareWith.command(contextOf({ diffId: "art_2" }))).toBeNull();
	});
});

describe("diff.compare (#849)", () => {
	const data = {
		threadId: "msg_1",
		threadPath: "/channels/dev/threads/msg_1",
		to: "art_2",
		from: "art_1",
		surface: "page",
		mode: "split",
	};

	it("asks the hub what changed since the earlier version and opens the answer, raising no notice", () => {
		expect(compare.command(contextOf(data))).toMatchObject({
			type: "get_diff_comparison",
			payload: {
				threadId: "msg_1",
				threadPath: "/channels/dev/threads/msg_1",
				to: "art_2",
				from: "art_1",
				surface: "page",
				mode: "split",
			},
			meta: { thenOpen: true, quietFailure: true },
		});
	});

	it("is the panel unless the page is said, and without a mode unless the URL has one", () => {
		expect(
			compare.command(contextOf({ threadId: "msg_1", to: "art_2", from: "art_1" })),
		).toMatchObject({ payload: { threadPath: "", surface: "panel", mode: undefined } });
	});

	it("needs a thread and both versions", () => {
		for (const key of ["threadId", "to", "from"] as const) {
			expect(compare.command(contextOf({ ...data, [key]: "" }))).toBeNull();
		}
	});
});
