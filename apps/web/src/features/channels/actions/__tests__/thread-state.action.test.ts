import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { CloseThreadCommand } from "../../commands/close-thread.command";
import { ReopenThreadCommand } from "../../commands/reopen-thread.command";
import { threadStateActions } from "../thread-state.action";

const find = (id: string) => {
	const found = threadStateActions.find((action) => action.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("closing and reopening a thread (#287)", () => {
	it("x closes an open thread and does nothing for a closed one", () => {
		const close = find("thread.close");
		expect(close.command(contextOf({ threadId: "msg_1", threadState: "open" }))).toEqual(
			CloseThreadCommand({ threadId: "msg_1" }),
		);
		expect(close.command(contextOf({ threadId: "msg_1", threadState: "closed" }))).toBeNull();
		expect(close.command(emptyActionContext)).toBeNull();
	});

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
