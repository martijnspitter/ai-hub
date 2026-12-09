import { createSelector } from "@reduxjs/toolkit";
import { useSelector } from "react-redux";
import type { AskDetails } from "@/features/asks";
import type { InboxRootState } from "../store/inbox.slice";

const selectAskDetails = createSelector([(state: InboxRootState) => state.inbox.asks], (asks) => {
	const out: Record<string, AskDetails> = {};
	for (const ask of Object.values(asks)) {
		if (ask.detail) {
			out[ask.id] = ask.detail;
		}
	}
	return out as Readonly<Record<string, AskDetails>>;
});

/** What agents handed over with the asks you can see (#609), by ask id; asks that carry nothing have no entry. */
export function useAskDetailsRepository(): Readonly<Record<string, AskDetails>> {
	return useSelector(selectAskDetails);
}
