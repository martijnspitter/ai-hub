import { createAction } from "@reduxjs/toolkit";
import type { EventType, HubEvent, HubEventOf } from "../types/hub-event.types";

export type { EventType, HubEvent, HubEventOf };

/**
 * How server changes enter the store: one action per batch from the event stream adapter. Slices handle the event
 * types they care about in `extraReducers`; those reducers are the client-side projections (ADR-0018). Snapshots
 * (`bootstrapReceived`, and a feature's history reads) only seed them.
 */
export const eventsReceived = createAction<readonly HubEvent[]>("sync/eventsReceived");

/** Narrows an event to a type and, from the spec, that type's payload. */
export function isEventOfType<T extends EventType>(
	event: HubEvent,
	type: T,
): event is HubEventOf<T> {
	return event.type === type;
}
