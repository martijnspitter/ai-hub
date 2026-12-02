import { createEntityAdapter, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import type { Channel, ChannelCreatedPayload } from "../types/channel.types";
import { CHANNEL_CREATED } from "./channel-events";
import { channelsLoaded, channelThreadsLoaded } from "./snapshots";

const channels = createEntityAdapter<Channel>({
	sortComparer: (a, b) => a.name.localeCompare(b.name),
});

// Client-side projection of the messaging events (mirrors the server's channel projector).
const channelsSlice = createSlice({
	name: "channels",
	initialState: channels.getInitialState(),
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				channels.upsertMany(
					state,
					action.payload.channels.map(({ id, name, topic }) => ({ id, name, topic })),
				);
			})
			.addCase(channelsLoaded, (state, action) => {
				channels.upsertMany(state, action.payload);
			})
			.addCase(channelThreadsLoaded, (state, action) => {
				channels.upsertOne(state, action.payload.channel);
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType<ChannelCreatedPayload>(event, CHANNEL_CREATED)) {
						const { space_id, name, topic = "" } = event.payload;
						channels.setOne(state, { id: space_id, name, topic });
					}
				}
			})
			.addCase(signedOut, (state) => {
				channels.removeAll(state);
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

export const selectChannelByName = (state: ChannelsRootState, name: string) =>
	selectChannels(state).find((channel) => channel.name === name) ?? null;

export const selectChannelById = (state: ChannelsRootState, id: string) =>
	state.channels.entities[id] ?? null;
