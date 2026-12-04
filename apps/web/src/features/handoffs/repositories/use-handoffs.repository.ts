import { useSelector } from "react-redux";
import {
	type HandoffsRootState,
	selectHandoffAgents,
	selectHandoffDraft,
	selectHandoffMe,
} from "../store/handoffs.slice";
import type { HandoffAgent, HandoffDraft } from "../types/handoffs.types";

/** The agents last read; null until read. */
export function useHandoffAgentsRepository(): readonly HandoffAgent[] | null {
	return useSelector(selectHandoffAgents);
}

/** What is typed into the handoff form of this view scope; null before anything was typed. */
export function useHandoffDraftRepository(scope: string): HandoffDraft | null {
	return useSelector((state: HandoffsRootState) => selectHandoffDraft(state, scope));
}

/** You and your agent (null before bootstrap). */
export function useHandoffMeRepository() {
	return useSelector(selectHandoffMe);
}
