import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useScheduledAvailableRepository } from "../repositories/use-scheduled-available.repository";
import { useScheduledMessagesRepository } from "../repositories/use-scheduled-messages.repository";
import { ScheduledMessagesServiceToken } from "../services/scheduled-messages.service";

/**
 * The sidebar's "Scheduled" row (#309): there only while you have something scheduled, as Starred is. Reads your
 * scheduled messages once, so the row is there on a reload.
 */
export function useScheduledNav() {
	const service = useInjected(ScheduledMessagesServiceToken);
	const available = useScheduledAvailableRepository();
	const { messages } = useScheduledMessagesRepository();
	useEffect(() => {
		if (available) {
			void service.loadScheduled();
		}
	}, [service, available]);
	return { viewModel: { count: messages.length, visible: messages.length > 0 }, handlers: {} };
}
