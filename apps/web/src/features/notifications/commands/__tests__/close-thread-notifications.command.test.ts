import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { INotifierAdapter } from "../../adapters/notifier.adapter";
import {
	CloseThreadNotificationsCommand,
	createCloseThreadNotificationsHandler,
} from "../close-thread-notifications.command";

describe("CloseThreadNotificationsCommand handler", () => {
	it("is the local close_thread_notifications command", () => {
		expect(CloseThreadNotificationsCommand({ threadId: "msg_1" })).toMatchObject({
			type: "close_thread_notifications",
			kind: "local",
		});
	});

	it("closes the thread's notifications and dispatches nothing", () => {
		const closed: string[] = [];
		const dispatched: UnknownAction[] = [];

		createCloseThreadNotificationsHandler({
			closeThread: (threadId) => {
				closed.push(threadId);
			},
		} as INotifierAdapter)(CloseThreadNotificationsCommand({ threadId: "msg_1" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(closed).toEqual(["msg_1"]);
		expect(dispatched).toEqual([]);
	});
});
