import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { ReopenThreadCommand } from "../../commands/reopen-thread.command";
import { threadStateActions } from "../thread-state.action";

const find = (id: string) => {
	const found = threadStateActions.find((action) => action.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("reopening a thread (#287)", () => {
	it("shift+r reopens a closed or an archived thread, not an open one", () => {
		const reopen = find("thread.reopen");
		for (const threadState of ["closed", "archived"]) {
			expect(reopen.command(contextOf({ threadId: "msg_1", threadState }))).toEqual(
				ReopenThreadCommand({ threadId: "msg_1" }),
			);
		}
		expect(reopen.command(contextOf({ threadId: "msg_1", threadState: "open" }))).toBeNull();
	});
});
