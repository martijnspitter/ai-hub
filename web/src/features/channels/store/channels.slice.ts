import { createEntityAdapter, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import type { Channel, ChannelCreatedPayload } from "../types/channel.types";

const CHANNEL_CREATED = "channel.created";

/** The event types this slice projects; the event stream adapter subscribes to them. */
export const channelEventTypes = [CHANNEL_CREATED] as const;

const channels = createEntityAdapter<Channel>({
	sortComparer: (a, b) => a.name.localeCompare(b.name),
});

// Client-side projection of the messaging events (mirrors the server's channel projector).
const channelsSlice = createSlice({
	name: "channels",
	initialState: channels.getInitialState(),
	reducers: {},
	extraReducers: (builder) => {
		builder.addCase(eventsReceived, (state, action) => {
			for (const event of action.payload) {
				if (isEventOfType<ChannelCreatedPayload>(event, CHANNEL_CREATED)) {
					const { space_id, name, topic = "" } = event.payload;
					channels.setOne(state, { id: space_id, name, topic });
				}
			}
		});
	},
});

export const channelsReducer = channelsSlice.reducer;
export type ChannelsState = ReturnType<typeof channelsReducer>;

export interface ChannelsRootState {
	readonly channels: ChannelsState;
}

export const { selectAll: selectChannels } = channels.getSelectors(
	(state: ChannelsRootState) => state.channels,
);
