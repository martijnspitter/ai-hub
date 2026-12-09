import { createEntityAdapter, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { type Channel, toNotifyMode } from "../types/channel.types";
import {
	CHANNEL_CREATED,
	CHANNEL_REPO_SET,
	MEMBER_JOINED,
	MEMBER_LEFT,
	REPO_ADDED,
	REPO_REMOVED,
	SPACE_NOTIFY_SET,
} from "./channel-events";
import { channelsLoaded, channelThreadsLoaded } from "./snapshots";

const channels = createEntityAdapter<Channel>({
	sortComparer: (a, b) => a.name.localeCompare(b.name),
});

// Client-side projection of the messaging events (mirrors the server's channel projector). `meId` is who the web acts
// as: their join or leave changes their membership, those of others only the member count.
const channelsSlice = createSlice({
	name: "channels",
	initialState: channels.getInitialState({ meId: "" }),
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.meId = action.payload.me.acting_as.id;
				channels.upsertMany(
					state,
					action.payload.channels.map(
						({ id, name, topic, member_count, repo, repo_removed, notify }) => ({
							id,
							name,
							topic,
							isMember: true,
							memberCount: member_count,
							...(repo ? { repo } : {}),
							...(repo && repo_removed ? { repoRemoved: true } : {}),
							...(notify ? { notify: toNotifyMode(notify) } : {}),
						}),
					),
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
					if (isEventOfType(event, CHANNEL_CREATED)) {
						const { space_id, name, topic = "", repo } = event.payload;
						const known = state.entities[space_id];
						channels.setOne(state, {
							id: space_id,
							name,
							topic,
							// The creator's own `space.member_joined` follows and makes them the first member.
							isMember: known?.isMember ?? false,
							memberCount: known?.memberCount ?? 0,
							...(repo ? { repo } : {}),
						});
					} else if (isEventOfType(event, CHANNEL_REPO_SET)) {
						const known = state.entities[event.payload.space_id];
						if (known) {
							// The hub only lets a repo on the org's list be set: the new one is not a removed repo.
							const { repo: _old, repoRemoved: _removed, ...rest } = known;
							channels.setOne(state, {
								...rest,
								...(event.payload.repo ? { repo: event.payload.repo } : {}),
							});
						}
					} else if (isEventOfType(event, REPO_REMOVED) || isEventOfType(event, REPO_ADDED)) {
						// A repo an admin took off the org's list (or put back) changes how the channels that keep it read it (#617).
						const removed = event.type === REPO_REMOVED;
						for (const channel of Object.values(state.entities)) {
							if (channel.repo === event.payload.remote && !!channel.repoRemoved !== removed) {
								const { repoRemoved: _old, ...rest } = channel;
								channels.setOne(state, removed ? { ...rest, repoRemoved: true } : rest);
							}
						}
					} else if (isEventOfType(event, SPACE_NOTIFY_SET)) {
						// Your own setting only: the stream may carry your agent's, which is separate (ADR-0027).
						const { space_id, actor_id, mode } = event.payload;
						if (actor_id === state.meId && state.entities[space_id]) {
							channels.updateOne(state, {
								id: space_id,
								changes: { notify: toNotifyMode(mode) },
							});
						}
					} else if (isEventOfType(event, MEMBER_JOINED) || isEventOfType(event, MEMBER_LEFT)) {
						const known = state.entities[event.payload.space_id];
						if (known) {
							const joined = event.type === MEMBER_JOINED;
							channels.updateOne(state, {
								id: known.id,
								changes: {
									memberCount: Math.max(known.memberCount + (joined ? 1 : -1), 0),
									...(event.payload.actor_id === state.meId ? { isMember: joined } : {}),
								},
							});
						}
					}
				}
			})
			.addCase(signedOut, (state) => {
				channels.removeAll(state);
			});
	},
});

export const channelsReducer = channelsSlice.reducer;
type ChannelsState = ReturnType<typeof channelsReducer>;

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
