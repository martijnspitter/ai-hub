import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { withLinkedItemChange, withoutLinkedIssue } from "@/features/references";
import { ACTIVITY_PAGE, type ThreadOverview } from "../types/overview.types";
import { overviewRelevantTypes } from "./thread-overview-events";

interface ThreadOverviewState {
	/** What the hub last said about a thread; only threads someone opened the panel of. */
	readonly byThread: Record<string, ThreadOverview>;
	/** How many activity entries each thread's panel asks for ("Show more" raises it). */
	readonly activityLimit: Record<string, number>;
	/** Counts the events that may have changed a thread's overview; a view reads it again when this moves. */
	readonly revisions: Record<string, number>;
	/** Events that named no thread: they count for every thread. */
	readonly anyRevision: number;
}

const initialState: ThreadOverviewState = {
	byThread: {},
	activityLimit: {},
	revisions: {},
	anyRevision: 0,
};

// `get_thread_overview` is a snapshot of derived state, never projected from events: an event that can change it only
// counts (`revisions`), and the panel reads it again after a pause (#390). A newer read replaces the older one.
const threadOverviewSlice = createSlice({
	name: "threadOverview",
	initialState,
	reducers: {
		threadOverviewLoaded(state, action: PayloadAction<ThreadOverview>) {
			// The overview is never changed in place, so its readonly arrays are kept as they are.
			state.byThread[action.payload.threadId] =
				action.payload as unknown as (typeof state.byThread)[string];
		},
		activityLimitChanged(state, action: PayloadAction<{ threadId: string; limit: number }>) {
			state.activityLimit[action.payload.threadId] = action.payload.limit;
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const linked = isEventOfType(event, "thread.linked_item_changed");
					if (linked || isEventOfType(event, "thread.issue_unlinked")) {
						// Applied in place, no read follows (#636, #643); a panel never read gets it with that read.
						const overview = state.byThread[event.payload.thread_id];
						if (overview) {
							const references = linked
								? withLinkedItemChange(overview.references, event.payload)
								: withoutLinkedIssue(overview.references, event.payload.issue);
							state.byThread[overview.threadId] = {
								...overview,
								references,
							} as unknown as (typeof state.byThread)[string];
						}
						continue;
					}
					if (!overviewRelevantTypes.has(event.type)) {
						continue;
					}
					const threadId = event.payload.thread_id;
					if (typeof threadId === "string") {
						state.revisions[threadId] = (state.revisions[threadId] ?? 0) + 1;
					} else {
						state.anyRevision += 1;
					}
				}
			});
	},
});

export const { threadOverviewLoaded, activityLimitChanged } = threadOverviewSlice.actions;
export const threadOverviewReducer = threadOverviewSlice.reducer;

export interface ThreadOverviewRootState {
	readonly threadOverview: ThreadOverviewState;
}

export const selectThreadOverview = (state: ThreadOverviewRootState, threadId: string) =>
	state.threadOverview.byThread[threadId];

export const selectActivityLimit = (state: ThreadOverviewRootState, threadId: string): number =>
	state.threadOverview.activityLimit[threadId] ?? ACTIVITY_PAGE;

/** How many events may have changed the thread's overview so far. */
export const selectOverviewRevision = (state: ThreadOverviewRootState, threadId: string): number =>
	(state.threadOverview.revisions[threadId] ?? 0) + state.threadOverview.anyRevision;
