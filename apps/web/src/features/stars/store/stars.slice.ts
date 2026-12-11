import { createAction, createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { channelsLoaded } from "@/features/channels";
import { SPACE_STAR_SET } from "./stars-events";

/** A star, as the hub says it stands for one space. */
export interface SpaceStar {
	readonly spaceId: string;
	readonly starred: boolean;
}

/** What a star command shows at once (and what its failure takes back); `space.star_set` settles it. */
export const starSet = createAction<SpaceStar>("stars/set");

/** A snapshot said where the stars stand (`list_direct_conversations`): the hub's word for each space it names. */
export const starsSeeded = createAction<readonly SpaceStar[]>("stars/seeded");

interface StarsState {
	/** Who the web acts as: only their own stars arrive as events. */
	meId: string;
	/** Ids (`spc_…`) of the channels and direct conversations you starred, on the hub. */
	ids: string[];
	/** Whether the conversations' stars are known too (the channels' come with the bootstrap). */
	ready: boolean;
}

const initialState: StarsState = { meId: "", ids: [], ready: false };

function apply(state: StarsState, { spaceId, starred }: SpaceStar): void {
	const at = state.ids.indexOf(spaceId);
	if (starred && at < 0) state.ids.push(spaceId);
	else if (!starred && at >= 0) state.ids.splice(at, 1);
}

// Client-side projection of the hub's stars (mirrors the messaging projector): seeded by the bootstrap's channels and
// the lists of channels and conversations, kept live by `space.star_set` (docs/design/05, decision 2).
const starsSlice = createSlice({
	name: "stars",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.meId = action.payload.me.acting_as.id;
				for (const { id, starred } of action.payload.channels) {
					apply(state, { spaceId: id, starred: !!starred });
				}
			})
			.addCase(channelsLoaded, (state, action) => {
				for (const { id, starred } of action.payload) {
					apply(state, { spaceId: id, starred: !!starred });
				}
			})
			.addCase(starsSeeded, (state, action) => {
				state.ready = true;
				for (const star of action.payload) apply(state, star);
			})
			.addCase(starSet, (state, action) => apply(state, action.payload))
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType(event, SPACE_STAR_SET) && event.actor.id === state.meId) {
						apply(state, { spaceId: event.payload.space_id, starred: event.payload.starred });
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const starsReducer = starsSlice.reducer;

export interface StarsRootState {
	readonly stars: StarsState;
}

/** Whether every star is known: the channels' (bootstrap) and the direct conversations' (their list). */
export const selectStarsReady = (state: StarsRootState): boolean => state.stars.ready;

/** The ids of the spaces you starred. */
export const selectStarred = (state: StarsRootState): readonly string[] => state.stars.ids;
