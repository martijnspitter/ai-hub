import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useScheduledMessagesRepository } from "../repositories/use-scheduled-messages.repository";
import { ScheduledMessagesServiceToken } from "../services/scheduled-messages.service";

/**
 * The sidebar's "Scheduled" row (#309): there only while you have something scheduled, as Starred is. Reads your
 * scheduled messages once, so the row is there on a reload.
 */
export function useScheduledNav() {
	const service = useInjected(ScheduledMessagesServiceToken);
	const { messages, loaded } = useScheduledMessagesRepository();
	// Once: the events keep it live, and a remount (the layout changing at the breakpoint) reads nothing again.
	useEffect(() => {
		if (!loaded) {
			void service.loadScheduled();
		}
	}, [service, loaded]);
	return { viewModel: { count: messages.length, visible: messages.length > 0 }, handlers: {} };
}
