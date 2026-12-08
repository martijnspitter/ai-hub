import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { ArchiveThreadCommand } from "../../commands/archive-thread.command";
import { ChangeCloseConfirmationCommand } from "../../commands/change-close-confirmation.command";
import { CloseThreadCommand } from "../../commands/close-thread.command";
import { threadLifecycleActions } from "../thread-lifecycle.action";

const find = (id: string) => {
	const found = threadLifecycleActions.find((action) => action.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("closing and archiving a thread (#287, #584)", () => {
	it("x closes an open thread and does nothing for a closed one", () => {
		const close = find("thread.close");
		expect(close.keybinding).toBe("x");
		expect(close.command(contextOf({ threadId: "msg_1", threadState: "open" }))).toEqual(
			CloseThreadCommand({ threadId: "msg_1" }),
		);
		expect(close.command(contextOf({ threadId: "msg_1", threadState: "closed" }))).toBeNull();
		expect(close.command(emptyActionContext)).toBeNull();
	});

	it("shift+e archives an open and a closed thread, not an archived one", () => {
		const archive = find("thread.archive");
		expect(archive.keybinding).toBe("shift+e");
		for (const threadState of ["open", "closed"]) {
			expect(archive.command(contextOf({ threadId: "msg_1", threadState }))).toEqual(
				ArchiveThreadCommand({ threadId: "msg_1" }),
			);
		}
		expect(archive.command(contextOf({ threadId: "msg_1", threadState: "archived" }))).toBeNull();
	});

	it("what the command centre runs carries where it was started", () => {
		const data = { threadId: "msg_1", threadState: "open", origin: "command-centre" };
		expect(find("thread.close").command(contextOf(data))).toEqual(
			CloseThreadCommand({ threadId: "msg_1", origin: "command-centre" }),
		);
		expect(find("thread.archive").command(contextOf(data))).toEqual(
			ArchiveThreadCommand({ threadId: "msg_1", origin: "command-centre" }),
		);
	});

	it("the selected thread of a list does the same", () => {
		const data = { threadId: "msg_2", threadState: "open" };
		expect(find("thread.closeSelected").command(contextOf(data))).toEqual(
			CloseThreadCommand({ threadId: "msg_2" }),
		);
		expect(find("thread.archiveSelected").command(contextOf(data))).toEqual(
			ArchiveThreadCommand({ threadId: "msg_2" }),
		);
	});

	it("close anyway and archive anyway repeat the call with the asks cancelled", () => {
		const confirm = find("thread.confirm");
		expect(confirm.command(contextOf({ threadId: "msg_1", intent: "close" }))).toEqual(
			CloseThreadCommand({ threadId: "msg_1", anyway: true }),
		);
		expect(confirm.command(contextOf({ threadId: "msg_1", intent: "archive" }))).toEqual(
			ArchiveThreadCommand({ threadId: "msg_1", anyway: true }),
		);
		expect(confirm.command(emptyActionContext)).toBeNull();
	});

	it("keeping it open dismisses the confirmation, and showing hands it to the thread", () => {
		expect(find("thread.keepOpen").command(contextOf({ threadId: "msg_1" }))).toEqual(
			ChangeCloseConfirmationCommand({ threadId: "msg_1", change: "dismiss" }),
		);
		expect(find("thread.confirmShown").command(contextOf({ threadId: "msg_1" }))).toEqual(
			ChangeCloseConfirmationCommand({ threadId: "msg_1", change: "shown" }),
		);
	});
});
