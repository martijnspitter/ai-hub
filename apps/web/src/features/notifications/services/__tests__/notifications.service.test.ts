import { describe, expect, it } from "vitest";
import type { AnyCommand } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import type { Message } from "@/features/channels";
import { ShowInboxNotificationCommand } from "../../commands/show-inbox-notification.command";
import type { InboxArrivalRecord } from "../../types/notifications.types";
import { NotificationsService, toInboxNotification } from "../notifications.service";

const message: Message = {
	id: "msg_2",
	threadId: "msg_1",
	channelId: "spc_dev",
	author: { type: "agent", id: "agt_bob", handle: "bob/agent", display_name: "Bob's agent" },
	body: "PR is up:\n\nhttps://example.test/pull/1",
	via: null,
	createdAt: "2026-12-01T10:00:00Z",
	version: 1,
};

const record = (overrides: Partial<InboxArrivalRecord> = {}): InboxArrivalRecord => ({
	arrival: {
		itemId: "inb_1",
		kind: "reply",
		messageId: "msg_2",
		threadId: "msg_1",
		spaceId: "spc_dev",
	},
	message,
	channelName: "dev",
	...overrides,
});

describe("toInboxNotification", () => {
	it("says who and why, previews the message on one line, and opens the thread", () => {
		expect(toInboxNotification(record())).toEqual({
			itemId: "inb_1",
			threadId: "msg_1",
			title: "Bob's agent replied in your thread",
			body: "PR is up: https://example.test/pull/1",
			path: "/channels/dev/threads/msg_1",
		});
	});

	it("opens a direct conversation's thread, and cuts long messages", () => {
		const long = { ...message, body: "x".repeat(500) };
		const notification = toInboxNotification(
			record({
				arrival: {
					itemId: "inb_2",
					kind: "dm",
					messageId: "msg_2",
					threadId: "msg_1",
					spaceId: "spc_bob",
				},
				message: long,
				channelName: null,
			}),
		);

		expect(notification.title).toBe("Bob's agent sent you a message");
		expect(notification.path).toBe("/direct/spc_bob/threads/msg_1");
		expect(notification.body).toHaveLength(140);
		expect(notification.body.endsWith("…")).toBe(true);
	});
});

describe("NotificationsService", () => {
	it("executes ShowInboxNotificationCommand with the notification", async () => {
		const executed: AnyCommand[] = [];
		const bus: ICommandBus = {
			execute: async (command) => {
				executed.push(command);
				return { ok: true, value: undefined as never };
			},
		};

		await new NotificationsService(bus).notify(record());

		expect(executed).toEqual([ShowInboxNotificationCommand(toInboxNotification(record()))]);
	});
});
