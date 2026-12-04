import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { CloseThreadNotificationsCommand } from "../../commands/close-thread-notifications.command";
import { notificationsActions } from "../notifications.action";

describe("notifications.closeThread", () => {
	const close = notificationsActions.find((action) => action.id === "notifications.closeThread");

	it("closes the notifications of the thread you read", () => {
		expect(close?.command(contextOf({ threadId: "msg_1" }))).toEqual(
			CloseThreadNotificationsCommand({ threadId: "msg_1" }),
		);
	});

	it("creates nothing without a thread", () => {
		expect(close?.command(emptyActionContext)).toBeNull();
	});
});
