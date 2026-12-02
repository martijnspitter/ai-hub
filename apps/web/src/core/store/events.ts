import { createAction } from "@reduxjs/toolkit";
import type { HubEvent } from "../types/hub-event.types";

export type { HubEvent };

/**
 * How server changes enter the store: one action per batch from the event stream adapter. Slices handle the event
 * types they care about in `extraReducers`; those reducers are the client-side projections (ADR-0018). Snapshots
 * (`bootstrapReceived`, and a feature's history reads) only seed them.
 */
export const eventsReceived = createAction<readonly HubEvent[]>("sync/eventsReceived");

/** Narrows an event to a type and its payload shape. Payload shapes live with the feature that projects them. */
export function isEventOfType<TPayload>(
	event: HubEvent,
	type: string,
): event is HubEvent & { readonly payload: TPayload } {
	return event.type === type;
}
