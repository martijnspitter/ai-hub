import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { Artifact, ArtifactReadFailure } from "../types/design.types";
import { ARTIFACT_POSTED, ARTIFACT_WITHDRAWN } from "./designs-events";

interface DesignsState {
	/** The artifacts this client has read, by id. */
	readonly byId: Readonly<Record<string, Artifact>>;
	/** The problem code of the last read of an artifact that failed (`artifact_not_found`…), by id. */
	readonly failures: Readonly<Record<string, string>>;
}

const initialState: DesignsState = { byId: {}, failures: {} };

/** What a read adds to what is known: never takes a withdrawal back or shortens a chain. */
function withRead(state: DesignsState, read: Artifact): DesignsState {
	const known = state.byId[read.id];
	const { [read.id]: _failed, ...failures } = state.failures;
	const kept: Artifact = known
		? {
				...read,
				withdrawnAt: known.withdrawnAt ?? read.withdrawnAt,
				versions: known.versions.length > read.versions.length ? known.versions : read.versions,
			}
		: read;
	return { byId: { ...state.byId, [read.id]: kept }, failures };
}

// The artifacts this client has read (`get_artifact`), by id. Artifacts are immutable, so what can change is that one is
// withdrawn (`artifact.withdrawn`, or a read that finds it so: a withdrawn design is never un-withdrawn) and that a chain
// of versions grows (`artifact.posted` with `supersedes` in a chain we know). Snapshots only seed it and may be older than
// an event that overtook them, so a read never takes a withdrawal back or shortens a chain.
const designsSlice = createSlice({
	name: "designs",
	initialState,
	reducers: {
		// A read gives the artifact and every member of its chain (#849): each version's commit is what a comparison needs.
		artifactsLoaded: (state, action: PayloadAction<readonly Artifact[]>) =>
			action.payload.reduce(withRead, state),
		artifactReadFailed(state, action: PayloadAction<ArtifactReadFailure>) {
			state.failures[action.payload.id] = action.payload.code;
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(eventsReceived, (state, action) => {
				let byId = state.byId;
				for (const event of action.payload) {
					if (isEventOfType(event, ARTIFACT_WITHDRAWN)) {
						const known = byId[event.payload.artifact_id];
						if (known && known.withdrawnAt === null) {
							byId = { ...byId, [known.id]: { ...known, withdrawnAt: event.occurred_at } };
						}
					} else if (isEventOfType(event, ARTIFACT_POSTED)) {
						const { artifact_id: id, supersedes } = event.payload;
						const previous = supersedes ? byId[supersedes] : undefined;
						if (!previous || previous.versions.includes(id)) {
							continue;
						}
						// A new version of a design we know: every version's chain grows. The new one's metadata is a
						// `get_artifact` away (a viewer reads what its chain lists), so its content URL stays the adapter's.
						const versions = [...previous.versions, id];
						const grown = { ...byId };
						for (const version of versions) {
							const held = grown[version];
							if (held) {
								grown[version] = { ...held, versions };
							}
						}
						byId = grown;
					}
				}
				return byId === state.byId ? state : { ...state, byId };
			});
	},
});

export const { artifactsLoaded, artifactReadFailed } = designsSlice.actions;
export const designsReducer = designsSlice.reducer;

export interface DesignsRootState {
	readonly designs: DesignsState;
}

export const selectArtifacts = (state: DesignsRootState) => state.designs.byId;
export const selectArtifactFailures = (state: DesignsRootState) => state.designs.failures;
