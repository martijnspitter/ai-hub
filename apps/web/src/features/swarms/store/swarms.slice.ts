import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type {
	SwarmChannel,
	SwarmList,
	SwarmSettings,
	SwarmSettingsDraft,
} from "../types/swarms.types";
import {
	SWARM_SETTINGS_UPDATED,
	type SwarmSettingsUpdatedPayload,
	swarmChannelEventTypes,
} from "./swarms-events";

export interface SwarmSettingsDraftChange {
	readonly scope: string;
	readonly change: SwarmSettingsDraft;
}

export interface SwarmsState {
	/** Swarm channels read so far, by swarm id. */
	readonly channels: Record<string, SwarmChannel>;
	/** Counts the events that change a swarm channel: views read the channel again. */
	readonly changes: number;
	/** Your agent's swarms (live and archived) as last read; null before. */
	readonly list: SwarmList | null;
	/** How your agent's swarms run, as last read; null before. */
	readonly settings: SwarmSettings | null;
	/** What is typed into the settings form, by the form's view scope. */
	readonly drafts: Record<string, SwarmSettingsDraft>;
}

const initialState: SwarmsState = {
	channels: {},
	changes: 0,
	list: null,
	settings: null,
	drafts: {},
};

const channelEvents: ReadonlySet<string> = new Set(swarmChannelEventTypes);

// Channels and settings come from reads. swarm.settings_updated (the owner's save, in any tab) changes the settings in
// place; any event of a swarm or its channel only tells the open channel to be read again.
const swarmsSlice = createSlice({
	name: "swarms",
	initialState,
	reducers: {
		swarmChannelLoaded(state, action: PayloadAction<SwarmChannel>) {
			state.channels[action.payload.swarm.id] = action.payload;
		},
		swarmListLoaded(state, action: PayloadAction<SwarmList>) {
			state.list = action.payload;
		},
		swarmSettingsLoaded(state, action: PayloadAction<SwarmSettings>) {
			state.settings = action.payload;
		},
		swarmSettingsDraftChanged(state, action: PayloadAction<SwarmSettingsDraftChange>) {
			const { scope, change } = action.payload;
			state.drafts[scope] = { ...state.drafts[scope], ...change };
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(viewScopeEnded, (state, action) => {
				delete state.drafts[action.payload];
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (channelEvents.has(event.type)) {
						state.changes += 1;
					}
					if (
						state.settings &&
						isEventOfType<SwarmSettingsUpdatedPayload>(event, SWARM_SETTINGS_UPDATED)
					) {
						const { model, sub_agent_model, max_sub_agents } = event.payload;
						state.settings = {
							...state.settings,
							model,
							subAgentModel: sub_agent_model,
							maxSubAgents: max_sub_agents,
						};
					}
				}
			});
	},
});

export const {
	swarmChannelLoaded,
	swarmListLoaded,
	swarmSettingsLoaded,
	swarmSettingsDraftChanged,
} = swarmsSlice.actions;
export const swarmsReducer = swarmsSlice.reducer;

export interface SwarmsRootState {
	readonly swarms: SwarmsState;
}

export const selectSwarmChannel = (state: SwarmsRootState, swarmId: string) =>
	state.swarms.channels[swarmId] ?? null;
export const selectSwarmChanges = (state: SwarmsRootState) => state.swarms.changes;
export const selectSwarmSettings = (state: SwarmsRootState) => state.swarms.settings;
export const selectSwarmSettingsDraft = (state: SwarmsRootState, scope: string) =>
	state.swarms.drafts[scope] ?? null;

export const selectSwarmList = (state: SwarmsRootState) => state.swarms.list;
