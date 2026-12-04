import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { INotifierAdapter } from "../../adapters/notifier.adapter";
import { inboxArrivalHandled } from "../../store/notifications.slice";
import {
	createShowInboxNotificationHandler,
	ShowInboxNotificationCommand,
} from "../show-inbox-notification.command";

const notification = {
	itemId: "inb_1",
	threadId: "msg_1",
	title: "Bob replied in your thread",
	body: "PR is up",
	path: "/channels/dev/threads/msg_1",
};

function run(inView: boolean) {
	const shown: Parameters<INotifierAdapter["show"]>[0][] = [];
	const opened: string[] = [];
	const dispatched: UnknownAction[] = [];
	const notifier = {
		isAppInView: () => inView,
		show: (n) => {
			shown.push(n);
		},
	} as INotifierAdapter;
	createShowInboxNotificationHandler(notifier, (path) => opened.push(path))(
		ShowInboxNotificationCommand(notification),
		{ dispatch: (action) => dispatched.push(action) },
	);
	return { shown, opened, dispatched };
}

describe("ShowInboxNotificationCommand handler", () => {
	it("shows the item when the app isn't in view; clicking opens its thread", () => {
		const { shown, opened, dispatched } = run(false);

		expect(shown).toMatchObject([{ title: notification.title, body: "PR is up", tag: "inb_1" }]);
		shown[0]?.onClick();
		expect(opened).toEqual(["/channels/dev/threads/msg_1"]);
		expect(dispatched).toEqual([inboxArrivalHandled("inb_1")]);
	});

	it("shows nothing while the person looks at the app, and still dispatches once", () => {
		const { shown, dispatched } = run(true);

		expect(shown).toEqual([]);
		expect(dispatched).toEqual([inboxArrivalHandled("inb_1")]);
	});
});
