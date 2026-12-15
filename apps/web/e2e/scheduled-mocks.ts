// A small stand-in for the hub's send-later operations (#309), for the specs of Send later: a post with `send_at` answers
// 202 and the author's own stream carries `message.scheduled`; edit, cancel and send now do what the hub does and publish
// the events it does; the test plays the timer, `postDue`, and the failure, `fail`. Typed from the generated spec types.
import type { Page, Request } from "@playwright/test";
import type { EventPayload, EventType, HubEvent } from "../src/core/types/hub-event.types";
import type { components } from "../src/shared/api/schema.gen";
import { anna, hubEvent, type mockLiveEventStream } from "./hub-mocks";

export type ScheduledFixture = components["schemas"]["ScheduledMessage"];
type Message = components["schemas"]["Message"];

/** A pending scheduled message in a reply to a thread of #dev (`spc_dev`), as the hub lists it. */
export function scheduledFixture(
	id: string,
	over: Partial<ScheduledFixture> = {},
): ScheduledFixture {
	return {
		id,
		message_id: `msg_${id}`,
		kind: "reply",
		state: "pending",
		channel_id: "spc_dev",
		thread_id: "msg_root",
		body: "Restart the swarm once the limit resets.",
		send_at: "2026-12-16T12:30:00Z",
		version: 1,
		created_at: "2026-12-16T09:00:00Z",
		...over,
	};
}

type Live = Awaited<ReturnType<typeof mockLiveEventStream>>;

/** What a spec can read of the hub's side: the scheduled messages it holds now, and the requests it answered. */
export interface ScheduledHub {
	/** Pending and failed ones, as `list_scheduled_messages` answers. */
	readonly held: () => readonly ScheduledFixture[];
	readonly scheduled: readonly Request[];
	readonly edits: readonly Request[];
	readonly cancels: readonly Request[];
	readonly sends: readonly Request[];
	/** The hub's timer: posts the message at its time, as an ordinary `message.posted` carrying `scheduled_id`; `late` says when it was meant for. */
	readonly postDue: (id: string, late?: boolean) => void;
	/** The hub could not post it: `message.schedule_failed`. */
	readonly fail: (id: string, code: string, message: string) => void;
}

/**
 * Answers the send-later operations from a small in-memory hub and publishes their events on `live`, the way the
 * hub does on the author's own stream. `initial` are already held when the page loads.
 */
export async function mockScheduledHub(
	page: Page,
	live: Live,
	initial: readonly ScheduledFixture[] = [],
): Promise<ScheduledHub> {
	const held = new Map(initial.map((item) => [item.id, item]));
	const scheduled: Request[] = [];
	const edits: Request[] = [];
	const cancels: Request[] = [];
	const sends: Request[] = [];
	let seq = 1000;
	let created = 0;
	const publish = <T extends EventType>(type: T, payload: EventPayload<T>) =>
		live.publish(hubEvent(++seq, type, `scheduled:${anna.id}`, payload));

	const posted = (item: ScheduledFixture, scheduledFor?: string): Message => ({
		id: item.message_id,
		thread_id: item.thread_id,
		channel_id: item.channel_id,
		author: anna,
		body: item.body,
		version: 1,
		created_at: "2026-12-16T12:30:05Z",
		scheduled_id: item.id,
		...(scheduledFor ? { scheduled_for: scheduledFor } : {}),
	});

	await page.route(
		(url) => url.pathname === "/v1/scheduled-messages",
		(route) => route.fulfill({ json: { data: [...held.values()], next_cursor: null } }),
	);

	// A post with `send_at` is held: a thread started in a channel or a direct conversation, or a reply.
	await page.route(
		(url) =>
			/^\/v1\/(threads\/[^/]+\/replies|channels\/[^/]+\/messages|conversations\/[^/]+\/messages)$/.test(
				url.pathname,
			),
		(route) => {
			const request = route.request();
			const body = request.postDataJSON() as { body: string; send_at?: string };
			if (request.method() !== "POST" || !body.send_at) {
				return route.fallback();
			}
			scheduled.push(request);
			const path = new URL(request.url()).pathname.split("/");
			const reply = path[2] === "threads";
			created += 1;
			const item = scheduledFixture(`sch_new${created}`, {
				kind: reply ? "reply" : "new_thread",
				channel_id: reply ? "spc_dev" : (path[3] ?? "spc_dev"),
				thread_id: reply ? (path[3] ?? "msg_root") : `msg_sch_new${created}`,
				message_id: `msg_sch_new${created}`,
				body: body.body,
				send_at: body.send_at,
			});
			held.set(item.id, item);
			publish("message.scheduled", {
				scheduled_id: item.id,
				message_id: item.message_id,
				thread_id: item.thread_id,
				space_id: item.channel_id,
				author_id: anna.id,
				body: item.body,
				send_at: item.send_at,
			});
			return route.fulfill({ status: 202, json: item });
		},
	);

	await page.route(
		(url) => /^\/v1\/scheduled-messages\/[^/]+$/.test(url.pathname),
		(route) => {
			const request = route.request();
			const id = new URL(request.url()).pathname.split("/")[3] ?? "";
			const item = held.get(id);
			if (!item) {
				return route.fulfill({
					status: 404,
					contentType: "application/problem+json",
					json: {
						type: "about:blank",
						title: "Not found",
						status: 404,
						code: "scheduled_message_not_found",
						hint: "It was sent or cancelled.",
					},
				});
			}
			if (request.method() === "PATCH") {
				edits.push(request);
				const change = request.postDataJSON() as { body?: string; send_at?: string };
				const next = {
					...item,
					...(change.body !== undefined ? { body: change.body } : {}),
					...(change.send_at ? { send_at: change.send_at } : {}),
					version: item.version + 1,
				};
				held.set(id, next);
				publish("message.schedule_edited", {
					scheduled_id: id,
					message_id: next.message_id,
					thread_id: next.thread_id,
					body: next.body,
					send_at: next.send_at,
					version: next.version,
				});
				return route.fulfill({ json: next });
			}
			if (request.method() === "DELETE") {
				cancels.push(request);
				held.delete(id);
				publish("message.schedule_cancelled", {
					scheduled_id: id,
					message_id: item.message_id,
					thread_id: item.thread_id,
				});
				return route.fulfill({ json: { ...item, state: "cancelled", body: "" } });
			}
			return route.fallback();
		},
	);

	await page.route(
		(url) => /^\/v1\/scheduled-messages\/[^/]+\/send$/.test(url.pathname),
		(route) => {
			const request = route.request();
			sends.push(request);
			const id = new URL(request.url()).pathname.split("/")[3] ?? "";
			const item = held.get(id);
			if (!item) {
				return route.fulfill({ status: 404, json: {} });
			}
			held.delete(id);
			live.publish(postedEvent(++seq, item));
			return route.fulfill({ status: 201, json: posted(item) });
		},
	);

	const postedEvent = (at: number, item: ScheduledFixture, scheduledFor?: string): HubEvent =>
		hubEvent(at, "message.posted", `thread:${item.thread_id}`, {
			message_id: item.message_id,
			thread_id: item.thread_id,
			space_id: item.channel_id,
			author_id: anna.id,
			body: item.body,
			scheduled_id: item.id,
			...(scheduledFor ? { scheduled_for: scheduledFor } : {}),
		});

	return {
		held: () => [...held.values()],
		scheduled,
		edits,
		cancels,
		sends,
		postDue(id, late = false) {
			const item = held.get(id);
			if (!item) {
				throw new Error(`nothing scheduled as ${id}`);
			}
			held.delete(id);
			live.publish(postedEvent(++seq, item, late ? item.send_at : undefined));
		},
		fail(id, code, message) {
			const item = held.get(id);
			if (!item) {
				throw new Error(`nothing scheduled as ${id}`);
			}
			held.set(id, { ...item, state: "failed", failure: { code, message } });
			publish("message.schedule_failed", {
				scheduled_id: id,
				message_id: item.message_id,
				thread_id: item.thread_id,
				code,
				message,
			});
		},
	};
}
