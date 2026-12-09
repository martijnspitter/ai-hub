import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import {
	inboxArrivalHandled,
	notificationSettingsChanged,
	notificationsReducer,
	selectInboxArrivals,
	selectNotificationSettings,
} from "../notifications.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const bootstrap: HubBootstrap = {
	me: {
		user: { ...anna, email: "anna@acme.test", role: "admin", created_at: "2026-12-01T10:00:00Z" },
		agent: {
			id: "agt_anna",
			kind: "personal",
			handle: "anna/agent",
			display_name: "Anna's agent",
			created_at: "2026-12-01T10:00:00Z",
		},
		acting_as: anna,
	},
	channels: [],
	seq: 0,
	inbox_pending: 0,
	connected_services: [],
};

let seq = 0;
function event(type: string, payload: HubEvent["payload"]): HubEvent {
	seq++;
	return {
		seq,
		id: `evt_${seq}`,
		type,
		occurred_at: "2026-12-01T10:00:00Z",
		actor: anna,
		subject: "inbox",
		payload,
	};
}
const created = (id: string, recipient = "usr_anna") =>
	event("inbox.item_created", {
		item_id: id,
		recipient_id: recipient,
		kind: "reply",
		message_id: `msg_${id}`,
		thread_id: "msg_root",
		space_id: "spc_dev",
	});
const done = (id: string) => event("inbox.item_done", { item_id: id, recipient_id: "usr_anna" });

const on = notificationSettingsChanged({ enabled: true, permission: "granted" });
const off = notificationSettingsChanged({ enabled: false, permission: "granted" });

function given(...actions: Parameters<typeof notificationsReducer>[1][]) {
	const notifications = actions.reduce(
		notificationsReducer,
		notificationsReducer(undefined, { type: "init" }),
	);
	return { notifications };
}

const arrivalIds = (state: ReturnType<typeof given>) =>
	selectInboxArrivals(state).map((arrival) => arrival.itemId);

describe("notifications slice", () => {
	it("is off until the settings say otherwise", () => {
		expect(selectNotificationSettings(given())).toEqual({ enabled: false, permission: "default" });
	});

	it("queues your new inbox items while on", () => {
		const state = given(bootstrapReceived(bootstrap), on, eventsReceived([created("inb_1")]));

		expect(selectInboxArrivals(state)).toEqual([
			{
				itemId: "inb_1",
				kind: "reply",
				messageId: "msg_inb_1",
				threadId: "msg_root",
				spaceId: "spc_dev",
			},
		]);
	});

	it("queues nothing while off, and nothing of anyone else's inbox", () => {
		expect(
			arrivalIds(given(bootstrapReceived(bootstrap), eventsReceived([created("inb_1")]))),
		).toEqual([]);
		expect(
			arrivalIds(
				given(bootstrapReceived(bootstrap), on, eventsReceived([created("inb_2", "agt_anna")])),
			),
		).toEqual([]);
	});

	it("drops items once shown, done before they were shown, or when turned off", () => {
		const queued = [
			bootstrapReceived(bootstrap),
			on,
			eventsReceived([created("inb_1"), created("inb_2"), created("inb_3")]),
		];

		expect(arrivalIds(given(...queued, inboxArrivalHandled("inb_1")))).toEqual(["inb_2", "inb_3"]);
		expect(arrivalIds(given(...queued, eventsReceived([done("inb_2")])))).toEqual([
			"inb_1",
			"inb_3",
		]);
		expect(arrivalIds(given(...queued, off))).toEqual([]);
	});

	it("doesn't queue an item twice (an event replayed after a reconnect)", () => {
		const state = given(
			bootstrapReceived(bootstrap),
			on,
			eventsReceived([created("inb_1")]),
			eventsReceived([created("inb_1")]),
		);

		expect(arrivalIds(state)).toEqual(["inb_1"]);
	});

	it("resets on sign-out", () => {
		const state = given(
			bootstrapReceived(bootstrap),
			on,
			eventsReceived([created("inb_1")]),
			signedOut(),
		);

		expect(selectNotificationSettings(state).enabled).toBe(false);
		expect(arrivalIds(state)).toEqual([]);
	});
});
