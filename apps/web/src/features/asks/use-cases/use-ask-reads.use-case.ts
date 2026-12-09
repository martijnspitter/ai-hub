import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import {
	useReadAskDetailsRepository,
	useReadAskIdsRepository,
} from "../repositories/use-ask-reads.repository";
import { AsksServiceToken } from "../services/asks.service";
import type { AskDetails } from "../types/ask.types";

/**
 * Reads each of the asks by id once (#621), for the cards whose ask the inbox doesn't have: a card shows "Show context"
 * only when its ask carries context. Returns what the asks read carry; reads nothing again once an ask was read.
 */
export function useAskReads(askIds: readonly string[]): Readonly<Record<string, AskDetails>> {
	const service = useInjected(AsksServiceToken);
	const read = useReadAskIdsRepository();
	const details = useReadAskDetailsRepository();
	const missing = askIds.filter((id) => !read.includes(id)).join(",");
	useEffect(() => {
		for (const askId of missing ? missing.split(",") : []) {
			void service.loadAsk(askId);
		}
	}, [service, missing]);
	return details;
}
