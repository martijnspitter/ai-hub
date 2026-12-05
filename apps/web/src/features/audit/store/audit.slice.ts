import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import type { AuditEntry, AuditPage } from "../types/audit.types";

export interface AuditState {
	/** The kind the log is filtered to; null: every kind. */
	readonly type: string | null;
	readonly entries: readonly AuditEntry[];
	readonly nextCursor: string | null;
	/** Every kind seen so far, so the filter offers kinds a newer hub adds. */
	readonly seenTypes: readonly string[];
}

const initialState: AuditState = { type: null, entries: [], nextCursor: null, seenTypes: [] };

const auditSlice = createSlice({
	name: "audit",
	initialState,
	reducers: {
		/** A page arrived: the first page of a filter replaces the list, a next page of the same filter extends it. */
		auditPageLoaded(
			state,
			action: PayloadAction<{ type: string | null; append: boolean; page: AuditPage }>,
		) {
			const { type, append, page } = action.payload;
			if (append && type !== state.type) {
				return; // a late answer of a filter the person has left
			}
			state.type = type;
			state.entries = append ? [...state.entries, ...page.entries] : [...page.entries];
			state.nextCursor = page.nextCursor;
			for (const entry of page.entries) {
				if (!state.seenTypes.includes(entry.type)) {
					state.seenTypes.push(entry.type);
				}
			}
		},
	},
	extraReducers: (builder) => {
		builder.addCase(signedOut, () => initialState);
	},
});

export const { auditPageLoaded } = auditSlice.actions;
export const auditReducer = auditSlice.reducer;

export interface AuditRootState {
	readonly audit: AuditState;
}

export const selectAudit = (state: AuditRootState) => state.audit;
