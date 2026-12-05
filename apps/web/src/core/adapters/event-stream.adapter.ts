// The live event stream (SSE, `GET /v1/events`, operationId stream_events). Ingestion is an adapter, not a command
// (ADR-0018): it batches incoming events and dispatches one `eventsReceived(batch)` per batch, plus
// `connectionChanged` on status changes.
//
// Frames are named after the event type (`event: channel.created`), so `onmessage` never fires: the adapter listens
// to each type a slice projects. The browser still tracks `Last-Event-ID` for unhandled types, so resuming is exact.
import type { UnknownAction } from "@reduxjs/toolkit";
import { createToken } from "../di/container";
import { eventsReceived, type HubEvent } from "../store/events";
import { type ConnectionStatus, connectionChanged, streamReconnected } from "../store/sync.slice";

export interface IEventStreamAdapter {
	/** Opens the stream, resuming after `cursor` (the browser resumes with `Last-Event-ID` on reconnects). */
	start(cursor: number | null): void;
	stop(): void;
}

export const EventStreamAdapterToken = createToken<IEventStreamAdapter>("EventStreamAdapter");

/** The part of the browser `EventSource` the adapter uses, so tests can supply a fake. */
export interface EventSourceLike {
	onopen: ((event: Event) => void) | null;
	onerror: ((event: Event) => void) | null;
	readonly readyState: number;
	addEventListener(type: string, listener: (event: MessageEvent<string>) => void): void;
	close(): void;
}

const EVENT_SOURCE_CLOSED = 2;

export interface SseEventStreamOptions {
	dispatch: (action: UnknownAction) => void;
	/** The event types the store projects (e.g. `channel.created`); others are not delivered to the store. */
	eventTypes: readonly string[];
	url?: string;
	createEventSource?: (url: string) => EventSourceLike;
	/** Events arriving within this window are dispatched as one batch. */
	batchWindowMs?: number;
}

export function createSseEventStreamAdapter(options: SseEventStreamOptions): IEventStreamAdapter {
	const {
		dispatch,
		eventTypes,
		url = "/v1/events",
		createEventSource = (target) => new EventSource(target, { withCredentials: true }),
		batchWindowMs = 16,
	} = options;

	let source: EventSourceLike | null = null;
	let pending: HubEvent[] = [];
	let flushTimer: ReturnType<typeof setTimeout> | null = null;
	let lastSeq: number | null = null;
	let status: ConnectionStatus = "idle";

	const setStatus = (next: ConnectionStatus) => {
		if (next !== status) {
			status = next;
			dispatch(connectionChanged(next));
		}
	};

	const flush = () => {
		flushTimer = null;
		if (pending.length > 0) {
			const batch = pending;
			pending = [];
			dispatch(eventsReceived(batch));
		}
	};

	const receive = (message: MessageEvent<string>) => {
		const event = parseEvent(message.data);
		// At-least-once delivery: drop anything at or below what we already have.
		if (!event || (lastSeq !== null && event.seq <= lastSeq)) {
			return;
		}
		lastSeq = event.seq;
		pending.push(event);
		flushTimer ??= setTimeout(flush, batchWindowMs);
	};

	return {
		start(cursor) {
			if (source) {
				return;
			}
			lastSeq = cursor;
			const target = cursor === null ? url : `${url}?after=${cursor}`;
			setStatus("connecting");
			source = createEventSource(target);
			source.onopen = () => {
				if (status === "reconnecting") {
					dispatch(streamReconnected());
				}
				setStatus("open");
			};
			for (const type of new Set(eventTypes)) {
				source.addEventListener(type, receive);
			}
			source.onerror = () => {
				setStatus(source?.readyState === EVENT_SOURCE_CLOSED ? "closed" : "reconnecting");
			};
		},
		stop() {
			if (flushTimer !== null) {
				clearTimeout(flushTimer);
			}
			flush();
			source?.close();
			source = null;
			setStatus("closed");
		},
	};
}

function parseEvent(data: string): HubEvent | null {
	try {
		const value: unknown = JSON.parse(data);
		if (
			typeof value === "object" &&
			value !== null &&
			typeof (value as HubEvent).seq === "number" &&
			typeof (value as HubEvent).type === "string"
		) {
			return value as HubEvent;
		}
	} catch {
		// Not an event (malformed frame): ignore it rather than break the stream.
	}
	return null;
}
