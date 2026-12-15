import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { useScheduledAvailableRepository } from "../repositories/use-scheduled-available.repository";
import { useScheduledMessagesRepository } from "../repositories/use-scheduled-messages.repository";
import { whenOf } from "../services/schedule-time.mapper";
import { ScheduledMessagesServiceToken } from "../services/scheduled-messages.service";
import { scheduledCountLabel, scheduledHere } from "../services/scheduled-rows.mapper";

export interface ScheduledLineProps {
	/** The space of the composer; null before it exists. */
	readonly spaceId: string | null;
	/** The thread the composer replies in; null for the new threads of the space. */
	readonly threadId: string | null;
}

/**
 * "Scheduled (2) · next Today at 15:02" near a composer (#309): only while something of yours is scheduled for this
 * thread (or for new threads in this space), linking to the whole list.
 */
export function useScheduledLine({ spaceId, threadId }: ScheduledLineProps) {
	const service = useInjected(ScheduledMessagesServiceToken);
	const available = useScheduledAvailableRepository();
	const { messages, loaded } = useScheduledMessagesRepository();
	useEffect(() => {
		if (available && !loaded) {
			void service.loadScheduled();
		}
	}, [service, available, loaded]);
	const here = spaceId ? scheduledHere(messages, spaceId, threadId) : [];
	const next = here[0];
	return {
		viewModel: {
			visible: next !== undefined,
			label: scheduledCountLabel(here.length),
			next: next
				? translate("scheduled.line.next", { when: whenOf(Date.parse(next.sendAt), Date.now()) })
				: "",
			href: paths.scheduled,
			linkLabel: translate("scheduled.line.open"),
		},
		handlers: {},
	};
}
