import { useSelector } from "react-redux";
import {
	type AskReadsRootState,
	selectAskReads,
	selectReadAskDetails,
} from "../store/ask-reads.slice";
import type { AskDetails } from "../types/ask.types";

/** The ask ids read by id so far (#621), whether or not they carry anything. */
export function useReadAskIdsRepository(): readonly string[] {
	return useSelector(selectReadAskIds);
}

const selectReadAskIds = (state: AskReadsRootState) => Object.keys(selectAskReads(state));

/** What the asks read by id carry, by ask id; asks that carry nothing have no entry. */
export function useReadAskDetailsRepository(): Readonly<Record<string, AskDetails>> {
	return useSelector(selectReadAskDetails);
}
