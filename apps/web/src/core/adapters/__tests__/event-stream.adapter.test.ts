import type { UnknownAction } from "@reduxjs/toolkit";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { connectionChanged, streamReconnected } from "@/core/store/sync.slice";
import { createSseEventStreamAdapter, type EventSourceLike } from "../event-stream.adapter";

class FakeEventSource implements EventSourceLike {
	onopen: ((event: Event) => void) | null = null;
	onerror: ((event: Event) => void) | null = null;
	readyState = 0;
	closed = false;
	readonly listeners = new Map<string, Array<(event: MessageEvent<string>) => void>>();

	constructor(readonly url: string) {}

	addEventListener(type: string, listener: (event: MessageEvent<string>) => void) {
		this.listeners.set(type, [...(this.listeners.get(type) ?? []), listener]);
	}

	open() {
		this.readyState = 1;
		this.onopen?.(new Event("open"));
	}

	/** Delivers a named SSE frame (`event: <type>`), as the hub sends them. */
	emit(type: string, data: string) {
		for (const listener of this.listeners.get(type) ?? []) {
			listener(new MessageEvent(type, { data }));
		}
	}

	fail(readyState: number) {
		this.readyState = readyState;
		this.onerror?.(new Event("error"));
	}

	close() {
		this.closed = true;
	}
}

const event = (seq: number, type = "channel.created"): HubEvent => ({
	seq,
	id: `evt_${seq}`,
	type,
	occurred_at: "2026-12-01T10:00:00Z",
	actor: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
	subject: "space:spc_1",
	payload: { space_id: "spc_1", name: "web-app" },
});

const frame = (e: HubEvent) => JSON.stringify(e);

function setup() {
	const dispatched: UnknownAction[] = [];
	const sources: FakeEventSource[] = [];
	const adapter = createSseEventStreamAdapter({
		dispatch: (action) => dispatched.push(action),
		eventTypes: ["channel.created", "message.posted", "channel.created"],
		createEventSource: (url) => {
			const source = new FakeEventSource(url);
			sources.push(source);
			return source;
		},
		batchWindowMs: 10,
	});
	return { adapter, dispatched, source: () => sources[0] as FakeEventSource, sources };
}

describe("SSE event stream adapter", () => {
	beforeEach(() => {
		vi.useFakeTimers();
	});
	afterEach(() => {
		vi.useRealTimers();
	});

	it("resumes after the cursor and reports connection status", () => {
		const { adapter, dispatched, source } = setup();

		adapter.start(41);
		source().open();

		expect(source().url).toBe("/v1/events?after=41");
		expect(dispatched).toEqual([connectionChanged("connecting"), connectionChanged("open")]);
	});

	it("listens once to each projected event type and ignores the rest", () => {
		const { adapter, dispatched, source } = setup();
		adapter.start(null);
		dispatched.length = 0;

		source().emit("message.posted", frame(event(1, "message.posted")));
		source().emit("space.member_joined", frame(event(2, "space.member_joined")));
		vi.advanceTimersByTime(10);

		expect([...source().listeners.keys()]).toEqual(["channel.created", "message.posted"]);
		expect(source().listeners.get("channel.created")).toHaveLength(1);
		expect(dispatched).toEqual([eventsReceived([event(1, "message.posted")])]);
	});

	it("dispatches one eventsReceived per batch window", () => {
		const { adapter, dispatched, source } = setup();
		adapter.start(null);
		dispatched.length = 0;

		source().emit("channel.created", frame(event(1)));
		source().emit("channel.created", frame(event(2)));
		vi.advanceTimersByTime(10);
		source().emit("channel.created", frame(event(3)));
		vi.advanceTimersByTime(10);

		expect(dispatched).toEqual([eventsReceived([event(1), event(2)]), eventsReceived([event(3)])]);
	});

	it("drops duplicates, events at or below the cursor and malformed frames", () => {
		const { adapter, dispatched, source } = setup();
		adapter.start(1);
		dispatched.length = 0;

		source().emit("channel.created", frame(event(1)));
		source().emit("channel.created", frame(event(2)));
		source().emit("channel.created", frame(event(2)));
		source().emit("channel.created", "not json");
		source().emit("channel.created", JSON.stringify({ hello: "world" }));
		vi.advanceTimersByTime(10);

		expect(dispatched).toEqual([eventsReceived([event(2)])]);
	});

	it("reports reconnecting while the browser retries and closed when it gives up", () => {
		const { adapter, dispatched, source } = setup();
		adapter.start(null);
		source().open();
		dispatched.length = 0;

		source().fail(0);
		source().fail(2);

		expect(dispatched).toEqual([connectionChanged("reconnecting"), connectionChanged("closed")]);
	});

	it("reports a reconnect when the stream opens again after a drop, not the first time", () => {
		const { adapter, dispatched, source } = setup();
		adapter.start(null);
		source().open();
		expect(dispatched).not.toContainEqual(streamReconnected());

		source().fail(0);
		source().open();

		expect(dispatched.filter((action) => action.type === streamReconnected.type)).toHaveLength(1);
	});

	it("starts again from a new cursor after stop (signing out and in again)", () => {
		const { adapter, sources } = setup();
		adapter.start(41);
		adapter.stop();

		adapter.start(57);

		expect(sources.map((source) => source.url)).toEqual([
			"/v1/events?after=41",
			"/v1/events?after=57",
		]);
		expect(sources[1]?.closed).toBe(false);
	});

	it("flushes pending events and closes the source on stop", () => {
		const { adapter, dispatched, source, sources } = setup();
		adapter.start(null);
		adapter.start(null);
		dispatched.length = 0;

		source().emit("channel.created", frame(event(7)));
		adapter.stop();

		expect(sources).toHaveLength(1);
		expect(source().closed).toBe(true);
		expect(dispatched).toEqual([eventsReceived([event(7)]), connectionChanged("closed")]);
	});
});
